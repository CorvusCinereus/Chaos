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

func (a *Agent) Chat(userInput string, update func(token string) bool) (bool, []string) {
	stream := a.client.Responses.NewStreaming(a.ctx, responses.ResponseNewParams{
		Input:        responses.ResponseNewParamsInputUnion{OfString: openai.String(userInput)},
		Model:        a.model,
		Instructions: openai.String(Prompt),
		Tools:        []responses.ToolUnionParam{tools.WebSearchTool},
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
		if call.Name == "web_search" {
			var args struct {
				Query string `json:"query"`
			}
			_ = json.Unmarshal([]byte(call.Arguments), &args)
			output = tools.SearchWeb(a.ctx, args.Query)
		}

		toolOutputs = append(toolOutputs, output)
	}
	return true, toolOutputs
}

var Prompt = `说中文，输出Markdown。

你收到的消息是一个 JSON 数组，代表完整对话历史：
- role 为 "user"：用户输入
- role 为 "assistant"：你之前的回答
- role 为 "tool"：web_search 工具已经执行完成后的返回结果

当历史中存在 role 为 "tool" 的结果，并且该结果足以回答用户问题时，必须直接基于这些结果回答，不要对同一个问题重复调用 web_search。`
