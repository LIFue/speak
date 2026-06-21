package llm

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// defaultHTTPTimeout 是单次模型调用的默认超时。
const defaultHTTPTimeout = 60 * time.Second

// resolveHTTPClient 决定本次请求用哪个 HTTPClient：优先用 ctx 注入的，
// 否则用传入的默认 client，最后回退到带超时的标准库 client。
func resolveHTTPClient(ctx context.Context, defaultClient HTTPClient) HTTPClient {
	if c := HTTPClientFromContext(ctx); c != nil {
		return c
	}
	if defaultClient != nil {
		return defaultClient
	}
	return &http.Client{Timeout: defaultHTTPTimeout}
}

// doJSON 发起 JSON 请求并把响应体作为字符串返回。
//
// 安全：authorization 用于构造 Authorization/x-api-key 头，但绝不写入日志或 error。
// error 仅包含状态码与响应体片段（已截断），不含请求头。
func doJSON(ctx context.Context, client HTTPClient, method, url string, authorization func(req *http.Request), body any) (string, error) {
	payload, err := json.Marshal(body)
	if err != nil {
		return "", fmt.Errorf("构造请求体失败: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, method, url, strings.NewReader(string(payload)))
	if err != nil {
		return "", fmt.Errorf("构造请求失败: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	if authorization != nil {
		authorization(req)
	}

	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("调用模型服务失败: %w", err)
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("读取响应失败: %w", err)
	}
	text := string(raw)

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		// 截断避免在错误中泄露超长或敏感响应体；不打印请求头。
		snippet := text
		if len(snippet) > 500 {
			snippet = snippet[:500] + "..."
		}
		return "", fmt.Errorf("模型服务返回状态码 %d: %s", resp.StatusCode, snippet)
	}
	return text, nil
}

// extractFencedJSON 去除 ```json ... ``` 代码块包裹，返回可被解析的 JSON 文本。
func extractFencedJSON(s string) string {
	s = strings.TrimSpace(s)
	if !strings.HasPrefix(s, "```") {
		return s
	}
	// 去掉首行 ```json / ```
	if idx := strings.Index(s, "\n"); idx >= 0 {
		s = s[idx+1:]
	}
	s = strings.TrimSpace(s)
	// 去掉末尾 ```
	if strings.HasSuffix(s, "```") {
		s = s[:len(s)-3]
	}
	return strings.TrimSpace(s)
}

// trimToJSONObject 尝试从模型返回文本中截取首个完整 JSON 对象区段，
// 处理模型在 JSON 前后附带说明文字的情况。
func trimToJSONObject(s string) string {
	s = strings.TrimSpace(s)
	start := strings.IndexByte(s, '{')
	if start < 0 {
		return s
	}
	// 找到匹配的闭合大括号（忽略字符串内的）。
	depth := 0
	inStr := false
	escaped := false
	for i := start; i < len(s); i++ {
		c := s[i]
		if escaped {
			escaped = false
			continue
		}
		if c == '\\' && inStr {
			escaped = true
			continue
		}
		if c == '"' {
			inStr = !inStr
			continue
		}
		if inStr {
			continue
		}
		if c == '{' {
			depth++
		} else if c == '}' {
			depth--
			if depth == 0 {
				return s[start : i+1]
			}
		}
	}
	return s[start:]
}
