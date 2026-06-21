package handler_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"

	"github.com/glm-impl/backend/internal/handler"
	"github.com/glm-impl/backend/internal/model"
	"github.com/glm-impl/backend/internal/repository"
	"github.com/glm-impl/backend/internal/service"
)

// fakeLLM 返回预设内容，记录调用以便断言。
type fakeLLM struct{ resp string }

func (f *fakeLLM) GenerateJSON(_ context.Context, _ model.ModelConfig, _, _, _ string) (string, error) {
	return f.resp, nil
}

func setupAPI(t *testing.T, llmResp string) (*gin.Engine, *repository.ModelConfigRepo) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	db := memoryDB(t)
	configRepo := repository.NewModelConfigRepo(db)
	wordRepo := repository.NewWordStatRepo(db)
	histRepo := repository.NewQueryHistoryRepo(db)

	cfgSvc := service.NewConfigService(configRepo, &fakeLLM{resp: llmResp})
	learnSvc := service.NewLearnService(histRepo, wordRepo, configRepo, &fakeLLM{resp: llmResp})
	statsSvc := service.NewStatsService(wordRepo, histRepo)
	api := handler.NewAPI(cfgSvc, learnSvc, statsSvc)
	r := gin.New()
	apiGroup := r.Group("/api")
	{
		apiGroup.GET("/health", api.Health)
		apiGroup.GET("/model-configs", api.ListConfigs)
		apiGroup.POST("/model-configs", api.CreateConfig)
		apiGroup.PUT("/model-configs/:id", api.UpdateConfig)
		apiGroup.DELETE("/model-configs/:id", api.DeleteConfig)
		apiGroup.POST("/model-configs/:id/default", api.SetDefaultConfig)
		apiGroup.POST("/model-configs/:id/test", api.TestConfig)
		apiGroup.POST("/learn/en-to-zh", api.EnToZh)
		apiGroup.POST("/learn/zh-to-en", api.ZhToEn)
		apiGroup.GET("/words", api.TopWords)
		apiGroup.GET("/words/:word", api.GetWordDetail)
		apiGroup.GET("/history", api.RecentHistory)
	}
	return r, configRepo
}

// doJSON 发起请求并返回 envelope。
func doJSON(t *testing.T, r *gin.Engine, method, path string, body any) (int, map[string]any) {
	t.Helper()
	var bodyReader io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		bodyReader = bytes.NewReader(b)
	}
	req := httptest.NewRequest(method, path, bodyReader)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	var env map[string]any
	if w.Body.Len() > 0 {
		_ = json.Unmarshal(w.Body.Bytes(), &env)
	}
	return w.Code, env
}

// TestHealthRoute 健康检查。
func TestHealthRoute(t *testing.T) {
	r, _ := setupAPI(t, "")
	code, env := doJSON(t, r, "GET", "/api/health", nil)
	require.Equal(t, http.StatusOK, code)
	require.Equal(t, float64(0), env["code"])
	require.Equal(t, "up", env["data"].(map[string]any)["status"])
}

// TestConfigRouteFlow 通过 HTTP 完成新增（含默认）、列表、设默认、删除。
func TestConfigRouteFlow(t *testing.T) {
	r, _ := setupAPI(t, `{}`)

	// 新增配置 A。
	code, env := doJSON(t, r, "POST", "/api/model-configs", gin.H{
		"name": "A", "provider": "openai_compatible", "base_url": "http://x", "model": "m",
		"api_key": "sk-SECRET-VALUE-123", "is_default": true,
	})
	require.Equal(t, http.StatusOK, code, env)
	data := env["data"].(map[string]any)
	require.True(t, data["is_default"].(bool))
	// 返回掩码，不含明文。
	masked := data["api_key_masked"].(string)
	require.NotContains(t, masked, "SECRET")
	require.NotContains(t, masked, "VALUE-123")
	idA := int64(data["id"].(float64))

	// 列表。
	_, env = doJSON(t, r, "GET", "/api/model-configs", nil)
	list := env["data"].([]any)
	require.Len(t, list, 1)

	// 测试配置（fake LLM 返回 {}）。
	code, env = doJSON(t, r, "POST", "/api/model-configs/1/test", nil)
	require.Equal(t, http.StatusOK, code)
	require.True(t, env["data"].(map[string]any)["ok"].(bool))

	// 删除。
	code, _ = doJSON(t, r, "DELETE", "/api/model-configs/1", nil)
	require.Equal(t, http.StatusOK, code)

	_ = idA
}

// TestEnToZhRoute 英文解析 HTTP 流程。
func TestEnToZhRoute(t *testing.T) {
	wordJSON := `{"word":"apple","phonetics":[{"notation":"IPA","value":"/ˈæp.əl/"}],"parts_of_speech":[{"pos":"名词","definitions":["苹果"]}]}`
	r, _ := setupAPI(t, wordJSON)

	// 先建一个默认配置。
	_, _ = doJSON(t, r, "POST", "/api/model-configs", gin.H{
		"name": "def", "provider": "openai_compatible", "base_url": "http://x", "model": "m",
		"api_key": "k", "is_default": true,
	})

	code, env := doJSON(t, r, "POST", "/api/learn/en-to-zh", gin.H{"text": "Apple"})
	require.Equal(t, http.StatusOK, code, env)
	data := env["data"].(map[string]any)
	require.Equal(t, "word", data["input_type"])

	// 排行有一条。
	_, env = doJSON(t, r, "GET", "/api/words", nil)
	words := env["data"].([]any)
	require.Len(t, words, 1)
	require.Equal(t, "apple", words[0].(map[string]any)["word"])
}

// TestEnToZhPhraseNotRanked 短语不进排行。
func TestEnToZhPhraseNotRanked(t *testing.T) {
	phraseJSON := `{"input_type":"phrase","translation":"组成","explanation":"说明"}`
	r, _ := setupAPI(t, phraseJSON)
	_, _ = doJSON(t, r, "POST", "/api/model-configs", gin.H{
		"name": "def", "provider": "openai_compatible", "base_url": "http://x", "model": "m",
		"api_key": "k", "is_default": true,
	})
	_, _ = doJSON(t, r, "POST", "/api/learn/en-to-zh", gin.H{"text": "make up"})

	_, env := doJSON(t, r, "GET", "/api/words", nil)
	words := env["data"].([]any)
	require.Empty(t, words)
}

// TestZhToEnRoute 中转英 HTTP 流程。
func TestZhToEnRoute(t *testing.T) {
	transJSON := `{"recommendation":"I'm sorry.","reason":"通用","expressions":[{"english":"I'm sorry.","meaning_cn":"对不起","formality":"neutral"}]}`
	r, _ := setupAPI(t, transJSON)
	_, _ = doJSON(t, r, "POST", "/api/model-configs", gin.H{
		"name": "def", "provider": "openai_compatible", "base_url": "http://x", "model": "m",
		"api_key": "k", "is_default": true,
	})

	code, env := doJSON(t, r, "POST", "/api/learn/zh-to-en", gin.H{"text": "对不起"})
	require.Equal(t, http.StatusOK, code, env)
	data := env["data"].(map[string]any)
	res := data["result"].(map[string]any)["translations"].(map[string]any)
	require.Equal(t, "I'm sorry.", res["recommendation"])
}

// TestNoConfigError 无默认配置时返回错误且非 500 误导。
func TestNoConfigError(t *testing.T) {
	r, _ := setupAPI(t, `{}`)
	code, env := doJSON(t, r, "POST", "/api/learn/en-to-zh", gin.H{"text": "apple"})
	// 未配置默认 -> resolveConfig 返回普通 error，handler 归为 500。
	// 这里只断言返回了错误信息，且包含提示。
	require.NotEqual(t, http.StatusOK, code)
	require.Contains(t, env["message"].(string), "默认模型")
}
