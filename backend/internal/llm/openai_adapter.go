package llm

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/glm-impl/backend/internal/model"
)

// openAIAdapter 实现 OpenAI-compatible /v1/chat/completions 调用。
type openAIAdapter struct {
	client HTTPClient
}

// openAIChatRequest 是 /v1/chat/completions 的请求体。
// 仅保留本工具需要的字段，response_format 用于要求 JSON 输出。
type openAIChatRequest struct {
	Model          string                `json:"model"`
	Messages       []openAIChatMessage   `json:"messages"`
	Temperature    float64               `json:"temperature,omitempty"`
	ResponseFormat *openAIResponseFormat `json:"response_format,omitempty"`
}

type openAIChatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// openAIResponseFormat 要求模型返回 JSON。多数 OpenAI-compatible 服务都支持。
type openAIResponseFormat struct {
	Type string `json:"type"` // "json_object"
}

type openAIChatResponse struct {
	Choices []struct {
		Message openAIChatMessage `json:"message"`
	} `json:"choices"`
	Error *struct {
		Message string `json:"message"`
		Type    string `json:"type"`
	} `json:"error,omitempty"`
}

func (a *openAIAdapter) GenerateJSON(ctx context.Context, cfg model.ModelConfig, systemPrompt, userPrompt, schemaHint string) (string, error) {
	body := openAIChatRequest{
		Model: cfg.Model,
		Messages: []openAIChatMessage{
			{Role: "system", Content: buildJSONSystemPrompt(systemPrompt, schemaHint)},
			{Role: "user", Content: userPrompt},
		},
		Temperature:    0.2,
		ResponseFormat: &openAIResponseFormat{Type: "json_object"},
	}

	url := joinURL(cfg.BaseURL, resolveOpenAIPath(cfg.BaseURL))
	raw, err := doJSON(ctx, resolveHTTPClient(ctx, a.client), "POST", url, func(req *http.Request) {
		req.Header.Set("Authorization", "Bearer "+cfg.APIKey)
	}, body)
	if err != nil {
		return "", err
	}

	var resp openAIChatResponse
	if err := json.Unmarshal([]byte(raw), &resp); err != nil {
		return "", fmt.Errorf("解析 OpenAI 响应失败: %w", err)
	}
	if resp.Error != nil && resp.Error.Message != "" {
		return "", fmt.Errorf("模型服务报错: %s", resp.Error.Message)
	}
	if len(resp.Choices) == 0 {
		return "", fmt.Errorf("模型服务返回的 choices 为空")
	}
	return strings.TrimSpace(resp.Choices[0].Message.Content), nil
}
