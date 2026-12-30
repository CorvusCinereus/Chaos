package agent

import (
	"chaos/internal/agent/tools"
	"context"
	"encoding/json"

	"github.com/openai/openai-go/v4"
	"github.com/openai/openai-go/v4/option"
	"github.com/openai/openai-go/v4/responses"
	"github.com/openai/openai-go/v4/shared"
)

type Agent struct {
	ctx    context.Context
	client openai.Client
	model  shared.ResponsesModel
}

func NewAgent(ctx context.Context, config ModelConfig) *Agent {
	client := openai.NewClient(
		option.WithAPIKey(config.ApiKey),
		option.WithBaseURL(config.BaseUrl),
	)
	return &Agent{
		ctx:    ctx,
		client: client,
		model:  shared.ResponsesModel(config.Model),
	}
}

func (a *Agent) Chat(userInput string, update func(token string) bool, config AgentConfig) (bool, []string) {
	stream := a.client.Responses.NewStreaming(a.ctx, responses.ResponseNewParams{
		Input:        responses.ResponseNewParamsInputUnion{OfString: openai.String(userInput)},
		Model:        a.model,
		Instructions: openai.String(Prompt),
		Tools:        []responses.ToolUnionParam{tools.WebSearchTool, tools.ShellTool, tools.ReadFileTool, tools.WriteFileTool},
	})
	defer func() { _ = stream.Close() }()

	var completed *responses.Response
	stopped := false
	for stream.Next() {
		event := stream.Current()

		switch event.Type {
		case "response.output_text.delta":
			if update(event.Delta) {
				stopped = true
			}
		case "response.completed":
			r := event.AsResponseCompleted().Response
			completed = &r
		}

		if stopped {
			break
		}
	}

	if stopped || completed == nil {
		return false, []string{}
	}

	var calls []responses.ResponseFunctionToolCall
	for _, item := range completed.Output {
		if item.Type == "function_call" {
			calls = append(calls, item.AsFunctionCall())
		}
	}

	if len(calls) == 0 {
		return false, []string{}
	}
	var toolOutputs []string
	for _, call := range calls {
		output := "未知工具"
		switch call.Name {
		case "web_search":
			var args struct {
				Query string `json:"query"`
			}
			_ = json.Unmarshal([]byte(call.Arguments), &args)
			output = tools.SearchWeb(a.ctx, args.Query, config.Permission)
		case "run_shell":
			var args tools.ShellArgs
			args.TimeoutSeconds = 20
			_ = json.Unmarshal([]byte(call.Arguments), &args)
			output = tools.Execute(a.ctx, args, config.WorkSpace, config.Permission)
		case "read_file":
			var args tools.ReadFileArgs
			args.Length = -1
			args.Offset = 0
			_ = json.Unmarshal([]byte(call.Arguments), &args)
			output = tools.ReadFile(args, config.WorkSpace, config.Permission)
		case "write_file":
			var args tools.WriteFileArgs
			_ = json.Unmarshal([]byte(call.Arguments), &args)
			output = tools.WriteFile(args, config.WorkSpace, config.Permission)
		}

		toolOutputs = append(toolOutputs, output)
	}
	return true, toolOutputs
}
