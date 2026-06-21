package service

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/glm-impl/backend/internal/llm"
	"github.com/glm-impl/backend/internal/model"
)

// retrySystemSuffix 在第一次解析失败时附加，提示模型纠正输出。
const retrySystemSuffix = "\n\n【重要】上一次输出无法被解析为合法 JSON，请严格只输出 JSON 对象本身。"

// maxAttempts 是模型调用 + 修复重试的最大尝试次数。
const maxAttempts = 2

// callLLMWithRetry 调用模型并尝试解析；失败时附加修复提示重试一次。
//
// 返回原始 JSON 字符串（清洗后），解析交给调用方。这里只负责“拿到可解析的 JSON 文本”。
func callLLMWithRetry(ctx context.Context, client llm.Client, cfg model.ModelConfig, systemPrompt, userPrompt, schema string) (string, error) {
	var lastErr error
	for attempt := 1; attempt <= maxAttempts; attempt++ {
		sp := systemPrompt
		if attempt > 1 {
			sp = systemPrompt + retrySystemSuffix
		}
		raw, err := client.GenerateJSON(ctx, cfg, sp, userPrompt, schema)
		if err != nil {
			lastErr = err
			// 网络/鉴权类错误不重试解析，直接返回。
			return "", fmt.Errorf("调用模型失败: %w", err)
		}
		cleaned := llm.ExtractAndClean(raw)
		if isLikelyJSON(cleaned) {
			return cleaned, nil
		}
		lastErr = fmt.Errorf("模型返回内容不是合法 JSON")
	}
	return "", lastErr
}

// isLikelyJSON 粗略判断字符串是否像一个 JSON 对象。
func isLikelyJSON(s string) bool {
	s = strings.TrimSpace(s)
	if len(s) == 0 {
		return false
	}
	return s[0] == '{' || s[0] == '['
}

// ErrNoConfig 兜底错误，便于上层判断。
var ErrNoConfig = errors.New("未配置可用模型")
