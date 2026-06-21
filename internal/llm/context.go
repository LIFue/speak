package llm

import (
	"context"
	"net/http"
)

// HTTPClient 抽象出执行 HTTP 请求的能力，便于测试时注入 fake。
//
// 默认实现使用标准库 http.Client；测试可注入自定义实现。
type HTTPClient interface {
	Do(req *http.Request) (*http.Response, error)
}

// httpClientKey 仅用于在 ctx 中携带测试用的 HTTPClient。
type httpClientKey struct{}

// WithHTTPClient 把自定义 HTTPClient 放入 ctx，供测试注入。
func WithHTTPClient(ctx context.Context, c HTTPClient) context.Context {
	return context.WithValue(ctx, httpClientKey{}, c)
}

// HTTPClientFromContext 取出 ctx 中的 HTTPClient，没有则返回 nil。
func HTTPClientFromContext(ctx context.Context) HTTPClient {
	if c, ok := ctx.Value(httpClientKey{}).(HTTPClient); ok {
		return c
	}
	return nil
}
