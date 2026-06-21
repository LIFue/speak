package service_test

import (
	"context"

	"github.com/glm-impl/backend/internal/llm"
	"github.com/glm-impl/backend/internal/model"
)

// fakeLLMClient 是一个可编程的 LLM Client 替身，用于集成测试。
type fakeLLMClient struct {
	// Responses 按 FIFO 顺序返回；每个元素是一次调用的返回内容。
	Responses []string
	// Err 返回该错误时直接失败（优先于 Responses）。
	Err error
	// 记录每次调用的 prompt，便于断言。
	calls []callRecord
}

type callRecord struct {
	system string
	user   string
	schema string
}

func (f *fakeLLMClient) GenerateJSON(ctx context.Context, cfg model.ModelConfig, systemPrompt, userPrompt, schemaHint string) (string, error) {
	f.calls = append(f.calls, callRecord{system: systemPrompt, user: userPrompt, schema: schemaHint})
	if f.Err != nil {
		return "", f.Err
	}
	if len(f.Responses) == 0 {
		return `{"fallback":true}`, nil
	}
	resp := f.Responses[0]
	f.Responses = f.Responses[1:]
	return resp, nil
}

// 编译期确保实现 llm.Client。
var _ llm.Client = (*fakeLLMClient)(nil)
