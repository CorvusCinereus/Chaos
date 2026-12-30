package tools

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/BugraAkdemir/gosearch"
	"github.com/egoist/mygo"
	"github.com/openai/openai-go/v4/responses"
)

const maxContentRunes = 4000

var WebSearchTool = responses.ToolParamOfFunctionWithDescription(
	"web_search",
	"搜索互联网获取实时信息。返回若干条结果的标题、链接和摘要。若返回\"用户拒绝了操作\"立刻终止",
	map[string]any{
		"type": "object",
		"properties": map[string]any{
			"query": map[string]any{
				"type":        "string",
				"description": "搜索关键词",
			},
		},
		"required":             []string{"query"},
		"additionalProperties": false,
	},
	true,
)

func SearchWeb(ctx context.Context, query string, permission string) string {
	query = strings.TrimSpace(query)
	if query == "" {
		return "搜索失败: 搜索关键词为空"
	}

	if permission == "询问" {
		res, err := mygo.Dialog.Message(mygo.MessageOptions{
			Type:    mygo.MessageInfo,
			Title:   "询问",
			Detail:  "是否允许网络查询",
			Buttons: []string{"拒绝", "允许"},
		})
		if err != nil || res.Button == 0 {
			return "用户拒绝了操作"
		}
	}

	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	results, err := gosearch.Search(ctx, query, gosearch.Bing, gosearch.WithMaxResults(6), gosearch.WithFallback(gosearch.DuckDuckGo))
	if err != nil {
		return fmt.Sprintf("搜索失败:%s", err.Error())
	}
	if len(results) == 0 {
		return "没有找到相关结果"
	}

	var res strings.Builder
	for i, v := range results {
		page, err := gosearch.Fetch(ctx, v.URL, gosearch.WithMarkdown())
		if err == nil {
			content := []rune(page.Content)
			if len(content) > maxContentRunes {
				content = content[:maxContentRunes]
			}
			fmt.Fprintf(&res, "\n第%d条结果: %s\n链接:%s\n摘要:%s\n正文:%s\n", i+1, page.Title, page.URL, v.Snippet, string(content))
		}
	}
	return res.String()
}
