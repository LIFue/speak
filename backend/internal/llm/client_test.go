package llm_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/glm-impl/backend/internal/llm"
	"github.com/glm-impl/backend/internal/model"
)

// fakeTransport 记录最后一次请求并返回预设响应。
type fakeTransport struct {
	reqBody   []byte
	reqHeader http.Header
	reqURL    string
	resp      string
	status    int
}

func (f *fakeTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	f.reqURL = req.URL.String()
	f.reqHeader = req.Header.Clone()
	if req.Body != nil {
		b, _ := io.ReadAll(req.Body)
		f.reqBody = b
		_ = req.Body.Close()
	}
	resp := f.resp
	if resp == "" {
		resp = "{}"
	}
	return &http.Response{
		StatusCode: orDefault(f.status, 200),
		Body:       io.NopCloser(strings.NewReader(resp)),
		Header:     make(http.Header),
	}, nil
}

func orDefault(v, def int) int {
	if v == 0 {
		return def
	}
	return v
}

func newClient(t *testing.T, tr *fakeTransport) llm.Client {
	t.Helper()
	httpClient := &http.Client{Transport: tr}
	return llm.New(httpClient)
}

func baseCfg(provider model.Provider) model.ModelConfig {
	return model.ModelConfig{
		ID: 1, Name: "test", Provider: provider,
		BaseURL: "https://api.example.com", Model: "gpt-demo", APIKey: "sk-secret-1234567890",
	}
}

// TestOpenAIRequest 验证 OpenAI-compatible 请求体构造、URL、鉴权头与响应解析。
func TestOpenAIRequest(t *testing.T) {
	tr := &fakeTransport{resp: `{"choices":[{"message":{"role":"assistant","content":"{\"word\":\"apple\"}"}}]}`}
	ctx := llm.WithHTTPClient(context.Background(), &http.Client{Transport: tr})
	client := llm.New(nil)

	content, err := client.GenerateJSON(ctx, baseCfg(model.ProviderOpenAICompatible), "sys", "usr", "schema")
	require.NoError(t, err)
	require.Equal(t, `{"word":"apple"}`, content)

	// URL 拼接正确。
	require.Equal(t, "https://api.example.com/v1/chat/completions", tr.reqURL)

	// 鉴权头。
	require.Equal(t, "Bearer sk-secret-1234567890", tr.reqHeader.Get("Authorization"))

	// 请求体含 system + user 两条消息、response_format 为 json_object。
	var body map[string]any
	require.NoError(t, json.Unmarshal(tr.reqBody, &body))
	msgs := body["messages"].([]any)
	require.Len(t, msgs, 2)
	rf := body["response_format"].(map[string]any)
	require.Equal(t, "json_object", rf["type"])
}

// TestAnthropicRequest 验证 Anthropic 请求体构造、URL、x-api-key 与版本头。
func TestAnthropicRequest(t *testing.T) {
	tr := &fakeTransport{resp: `{"content":[{"type":"text","text":"{\"ok\":true}"}]}`}
	ctx := llm.WithHTTPClient(context.Background(), &http.Client{Transport: tr})
	client := llm.New(nil)

	content, err := client.GenerateJSON(ctx, baseCfg(model.ProviderAnthropic), "sys", "usr", "schema")
	require.NoError(t, err)
	require.Equal(t, `{"ok":true}`, content)

	require.Equal(t, "https://api.example.com/v1/messages", tr.reqURL)
	require.Equal(t, "sk-secret-1234567890", tr.reqHeader.Get("x-api-key"))
	require.Equal(t, "2023-06-01", tr.reqHeader.Get("anthropic-version"))

	var body map[string]any
	require.NoError(t, json.Unmarshal(tr.reqBody, &body))
	require.Equal(t, "gpt-demo", body["model"])
	// system 在顶层。
	require.NotEmpty(t, body["system"])
	msgs := body["messages"].([]any)
	require.Len(t, msgs, 1)
}

// TestLLMErrorStatus 验证非 2xx 返回错误且不泄露请求头。
func TestLLMErrorStatus(t *testing.T) {
	tr := &fakeTransport{status: 401, resp: `{"error":{"message":"invalid api key"}}`}
	ctx := llm.WithHTTPClient(context.Background(), &http.Client{Transport: tr})
	client := llm.New(nil)

	_, err := client.GenerateJSON(ctx, baseCfg(model.ProviderOpenAICompatible), "sys", "usr", "")
	require.Error(t, err)
	// 错误信息不含 Authorization / api key 明文。
	require.NotContains(t, err.Error(), "sk-secret")
	require.NotContains(t, err.Error(), "Authorization")
	require.Contains(t, err.Error(), "401")
}

// TestLLMInvalidConfig 缺字段时返回 ErrInvalidConfig。
func TestLLMInvalidConfig(t *testing.T) {
	client := llm.New(nil)
	_, err := client.GenerateJSON(context.Background(), model.ModelConfig{
		Provider: model.ProviderOpenAICompatible, BaseURL: "", Model: "", APIKey: "",
	}, "sys", "usr", "")
	require.ErrorIs(t, err, llm.ErrInvalidConfig)
}

// TestOpenAIVersionSegmentBaseURL 验证 base_url 已含版本段（如 GLM 的 /v4）时
// 不再重复拼接 /v1，避免 /v4/v1/chat/completions 这种 404 路径。
func TestOpenAIVersionSegmentBaseURL(t *testing.T) {
	cases := []struct {
		name    string
		baseURL string
		wantURL string
	}{
		{"GLM /v4", "https://open.bigmodel.cn/api/paas/v4", "https://open.bigmodel.cn/api/paas/v4/chat/completions"},
		{"OpenAI /v1", "https://api.openai.com/v1", "https://api.openai.com/v1/chat/completions"},
		{"裸 host 补 v1", "http://localhost:11434", "http://localhost:11434/v1/chat/completions"},
		{"带末尾斜杠", "https://open.bigmodel.cn/api/paas/v4/", "https://open.bigmodel.cn/api/paas/v4/chat/completions"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tr := &fakeTransport{resp: `{"choices":[{"message":{"content":"{}"}}]}`}
			ctx := llm.WithHTTPClient(context.Background(), &http.Client{Transport: tr})
			client := llm.New(nil)
			cfg := baseCfg(model.ProviderOpenAICompatible)
			cfg.BaseURL = tc.baseURL
			_, err := client.GenerateJSON(ctx, cfg, "sys", "usr", "")
			require.NoError(t, err)
			require.Equal(t, tc.wantURL, tr.reqURL, "base_url=%s", tc.baseURL)
		})
	}
}

// TestAnthropicVersionSegmentBaseURL 验证 Anthropic base_url 含版本段时只追加 /messages。
func TestAnthropicVersionSegmentBaseURL(t *testing.T) {
	tr := &fakeTransport{resp: `{"content":[{"type":"text","text":"{}"}]}`}
	ctx := llm.WithHTTPClient(context.Background(), &http.Client{Transport: tr})
	client := llm.New(nil)
	cfg := baseCfg(model.ProviderAnthropic)
	cfg.BaseURL = "https://api.anthropic.com/v1"
	_, err := client.GenerateJSON(ctx, cfg, "sys", "usr", "")
	require.NoError(t, err)
	require.Equal(t, "https://api.anthropic.com/v1/messages", tr.reqURL)
}

// TestExtractAndClean 覆盖代码块包裹与前后说明文字。
func TestExtractAndClean(t *testing.T) {
	require.JSONEq(t, `{"a":1}`, llm.ExtractAndClean("```json\n{\"a\":1}\n```"))
	require.JSONEq(t, `{"a":1}`, llm.ExtractAndClean("结果是：{\"a\":1} 结束"))
	require.JSONEq(t, `{"a":1}`, llm.ExtractAndClean("  {\"a\":1}  "))
}
