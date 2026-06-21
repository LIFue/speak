package llm

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/glm-impl/backend/internal/model"
)

// anthropicAdapter 实现 Anthropic /v1/messages 调用。
type anthropicAdapter struct {
	client HTTPClient
}

// anthropicAPIVersion 对应 Anthropic Messages API 的版本头。
const anthropicAPIVersion = "2023-06-01"

// anthropicMessagesRequest 是 /v1/messages 的请求体。
type anthropicMessagesRequest struct {
	Model       string                  `json:"model"`
	MaxTokens   int                     `json:"max_tokens"`
	System      string                  `json:"system,omitempty"`
	Messages    []anthropicMessage      `json:"messages"`
	Temperature float64                 `json:"temperature,omitempty"`
}

type anthropicMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type anthropicMessagesResponse struct {
	Content []struct {
		Type string `json:"type"`
		Text string `json:"text"`
	} `json:"content"`
	StopReason string `json:"stop_reason"`
	Error *struct {
		Type    string `json:"type"`
		Message string `json:"message"`
	} `json:"error,omitempty"`
}

func (a *anthropicAdapter) GenerateJSON(ctx context.Context, cfg model.ModelConfig, systemPrompt, userPrompt, schemaHint string) (string, error) {
	body := anthropicMessagesRequest{
		Model:       cfg.Model,
		MaxTokens:   2048,
		System:      buildJSONSystemPrompt(systemPrompt, schemaHint),
		Temperature: 0.2,
		Messages: []anthropicMessage{
			{Role: "user", Content: userPrompt},
		},
	}

	url := joinURL(cfg.BaseURL, resolveAnthropicPath(cfg.BaseURL))
	raw, err := doJSON(ctx, resolveHTTPClient(ctx, a.client), "POST", url, func(req *http.Request) {
		req.Header.Set("x-api-key", cfg.APIKey)
		req.Header.Set("anthropic-version", anthropicAPIVersion)
	}, body)
	if err != nil {
		return "", err
	}

	var resp anthropicMessagesResponse
	if err := json.Unmarshal([]byte(raw), &resp); err != nil {
		return "", fmt.Errorf("解析 Anthropic 响应失败: %w", err)
	}
	if resp.Error != nil && resp.Error.Message != "" {
		return "", fmt.Errorf("模型服务报错: %s", resp.Error.Message)
	}

	var b strings.Builder
	for _, block := range resp.Content {
		if block.Type == "text" {
			b.WriteString(block.Text)
		}
	}
	content := strings.TrimSpace(b.String())
	if content == "" {
		return "", fmt.Errorf("模型服务返回的内容为空")
	}
	return content, nil
}
