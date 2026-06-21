// Package llm 定义统一的 LLM 调用接口及其适配器实现。
//
// 设计目标：
//   - 业务层只依赖 Client 接口，不感知具体 provider 的请求/响应结构；
//   - 每个 provider 实现自己的请求体构造、响应解析与错误归一；
//   - 日志与错误信息中绝不包含 API Key 或 Authorization header。
package llm

import (
	"context"
	"errors"
	"fmt"

	"github.com/glm-impl/backend/internal/model"
)

// Client 是所有 provider 适配器需要实现的统一接口。
type Client interface {
	// GenerateJSON 让模型输出一段 JSON 文本。
	//
	// systemPrompt 描述角色与约束；userPrompt 描述具体任务；
	// schemaHint 是期望的 JSON 结构说明（文本形式即可），用于在 prompt 中约束输出。
	// 返回的 content 应为合法 JSON 字符串（可能带 ```json 代码块），由调用方解析。
	GenerateJSON(ctx context.Context, cfg model.ModelConfig, systemPrompt, userPrompt, schemaHint string) (string, error)
}

// ErrProviderNotSupported 表示不支持的 provider。
var ErrProviderNotSupported = errors.New("不支持的 provider")

// ErrInvalidConfig 表示模型配置缺失关键字段。
var ErrInvalidConfig = errors.New("模型配置不完整")

// New 根据配置中的 provider 选择对应适配器。
func New(httpClient HTTPClient) Client {
	return &router{httpClient: httpClient}
}

type router struct {
	httpClient HTTPClient
}

func (r *router) GenerateJSON(ctx context.Context, cfg model.ModelConfig, systemPrompt, userPrompt, schemaHint string) (string, error) {
	if err := validateConfig(cfg); err != nil {
		return "", err
	}
	switch cfg.Provider {
	case model.ProviderOpenAICompatible:
		return (&openAIAdapter{client: r.httpClient}).GenerateJSON(ctx, cfg, systemPrompt, userPrompt, schemaHint)
	case model.ProviderAnthropic:
		return (&anthropicAdapter{client: r.httpClient}).GenerateJSON(ctx, cfg, systemPrompt, userPrompt, schemaHint)
	default:
		return "", fmt.Errorf("%w: %s", ErrProviderNotSupported, cfg.Provider)
	}
}

func validateConfig(cfg model.ModelConfig) error {
	if cfg.BaseURL == "" {
		return fmt.Errorf("%w: base_url 为空", ErrInvalidConfig)
	}
	if cfg.Model == "" {
		return fmt.Errorf("%w: model 为空", ErrInvalidConfig)
	}
	if cfg.APIKey == "" {
		return fmt.Errorf("%w: api_key 为空", ErrInvalidConfig)
	}
	return nil
}
