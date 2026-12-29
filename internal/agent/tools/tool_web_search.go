package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/openai/openai-go/v4/responses"
)

var WebSearchTool = responses.ToolParamOfFunctionWithDescription(
	"web_search",
	"搜索互联网获取实时信息。返回若干条结果的标题、链接和摘要。",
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

const (
	baiduSearchURL = "https://m.baidu.com/s?word="
	baiduUserAgent = "Mozilla/5.0 (Linux; Android 12; Pixel 6) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Mobile Safari/537.36"
	maxResults     = 8
)

var (
	reResultStart = regexp.MustCompile(`<div[^>]+class="c-result result[^"]*"[^>]*>`)
	reTemplate    = regexp.MustCompile(`tpl='([^']*)'`)
	reResultMu    = regexp.MustCompile(`"mu":"([^"]*)"`)
	reResultURL   = regexp.MustCompile(`rl-link-data-url="([^"]*)"`)
	reTitle       = regexp.MustCompile(`(?s)<h3[^>]*>(.*?)</h3>`)
	reSummaryText = regexp.MustCompile(`(?s)class="[^"]*summary-text[^"]*"[^>]*>(.*?)</div>`)
	reSDataStart  = regexp.MustCompile(`<!--s-data:`)
	reHTMLComment = regexp.MustCompile(`(?s)<!--.*?-->`)
	reHTMLTag     = regexp.MustCompile(`<[^>]+>`)
	reWhitespace  = regexp.MustCompile(`\s+`)
)

type searchResult struct {
	Title   string
	Link    string
	Snippet string
}

type baiduSData struct {
	SummaryData *struct {
		GeneralLines []struct {
			Data []struct {
				Text string `json:"text"`
			} `json:"data"`
		} `json:"generalLines"`
	} `json:"summaryData"`
}

func SearchWeb(ctx context.Context, query string) string {
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	u := baiduSearchURL + url.QueryEscape(query)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return "搜索失败: " + err.Error()
	}
	req.Header.Set("User-Agent", baiduUserAgent)
	req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8")
	req.Header.Set("Accept-Language", "zh-CN,zh;q=0.9")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "搜索失败: " + err.Error()
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Sprintf("搜索失败: HTTP %d", resp.StatusCode)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return "搜索失败: " + err.Error()
	}
	page := string(body)

	if strings.Contains(page, "安全验证") {
		return "搜索失败: 百度返回安全验证页面"
	}

	results := parseBaiduResults(page)
	if len(results) == 0 {
		return "没有找到相关结果"
	}

	var b strings.Builder
	for i, r := range results {
		fmt.Fprintf(&b, "%d. [%s](%s)\n%s\n\n", i+1, r.Title, r.Link, r.Snippet)
	}
	return b.String()
}

func parseBaiduResults(page string) []searchResult {
	starts := reResultStart.FindAllStringIndex(page, -1)
	var results []searchResult
	for i, loc := range starts {
		end := len(page)
		if i+1 < len(starts) {
			end = starts[i+1][0]
		}
		block := page[loc[0]:end]

		head := block
		if idx := strings.IndexByte(block, '>'); idx >= 0 {
			head = block[:idx+1]
		}
		if m := reTemplate.FindStringSubmatch(head); len(m) > 1 {
			if strings.HasPrefix(m[1], "recommend_list") || strings.HasPrefix(m[1], "bk_polysemy") {
				continue
			}
		}

		link := ""
		if m := reResultMu.FindStringSubmatch(head); len(m) > 1 {
			link = html.UnescapeString(m[1])
		}
		if link == "" {
			if m := reResultURL.FindStringSubmatch(head); len(m) > 1 {
				link = html.UnescapeString(m[1])
			}
		}
		link = strings.TrimSpace(link)
		if link == "" {
			continue
		}

		title := ""
		if m := reTitle.FindStringSubmatch(block); len(m) > 1 {
			title = cleanText(m[1])
		}
		if title == "" {
			continue
		}

		snippet := extractSummary(block)
		results = append(results, searchResult{
			Title:   title,
			Link:    link,
			Snippet: snippet,
		})
		if len(results) >= maxResults {
			break
		}
	}
	return results
}

func extractSummary(block string) string {
	for _, loc := range reSDataStart.FindAllStringIndex(block, -1) {
		dec := json.NewDecoder(strings.NewReader(block[loc[1]:]))
		var data baiduSData
		if err := dec.Decode(&data); err != nil || data.SummaryData == nil {
			continue
		}
		var texts []string
		for _, line := range data.SummaryData.GeneralLines {
			for _, item := range line.Data {
				if t := strings.TrimSpace(item.Text); t != "" {
					texts = append(texts, t)
				}
			}
		}
		if len(texts) > 0 {
			return cleanText(strings.Join(texts, " "))
		}
	}
	if m := reSummaryText.FindStringSubmatch(block); len(m) > 1 {
		return cleanText(m[1])
	}
	return ""
}

func cleanText(s string) string {
	s = reHTMLComment.ReplaceAllString(s, "")
	s = reHTMLTag.ReplaceAllString(s, "")
	s = html.UnescapeString(s)
	return strings.TrimSpace(reWhitespace.ReplaceAllString(s, " "))
}
