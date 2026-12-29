package agent

import (
	"context"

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

func (a *Agent) Chat(userInput string, update func(token string) bool) {
	stream := a.client.Responses.NewStreaming(a.ctx, responses.ResponseNewParams{
		Input:        responses.ResponseNewParamsInputUnion{OfString: openai.String(userInput)},
		Model:        a.model,
		Instructions: openai.String(Prompt),
		Tools: []responses.ToolUnionParam{
			{OfWebSearch: &responses.WebSearchToolParam{
				Type: "web_search",
			}},
		},
	})
	defer func() { _ = stream.Close() }()

	for stream.Next() {
		event := stream.Current()
		if event.Type != "response.output_text.delta" {
			continue
		}
		if update(event.Delta) {
			break
		}
	}
}

var Prompt string = "说中文，输出Markdown"
