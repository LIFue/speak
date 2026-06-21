package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/glm-impl/backend/internal/model"
	"github.com/glm-impl/backend/internal/repository"
)

// ZhToEnRequest 是中文转英文的请求参数。
type ZhToEnRequest struct {
	Text          string `json:"text" binding:"required"`
	ModelConfigID int64  `json:"model_config_id"`
}

// ZhToEnResponse 是中文转英文的响应。
type ZhToEnResponse struct {
	ModelConfigID int64               `json:"model_config_id"`
	Result        model.LearnResults  `json:"result"`
}

// ZhToEn 执行中文转英文。
func (s *LearnService) ZhToEn(ctx context.Context, req ZhToEnRequest) (ZhToEnResponse, error) {
	text := strings.TrimSpace(req.Text)
	if text == "" {
		return ZhToEnResponse{}, errors.New("输入不能为空")
	}

	cfg, err := s.resolveConfig(ctx, req.ModelConfigID)
	if err != nil {
		return ZhToEnResponse{}, err
	}

	raw, err := callLLMWithRetry(ctx, s.llm, cfg, translationSystemPrompt, translationUserPrompt(text), translationSchemaHint)
	if err != nil {
		return ZhToEnResponse{}, err
	}

	result, err := parseTranslation(raw)
	if err != nil {
		return ZhToEnResponse{}, err
	}

	// 落库历史，direction=zh_to_en，input_type=chinese。
	if _, err := s.historyRepo.Create(ctx, model.QueryHistory{
		InputText:     text,
		InputType:     model.InputTypeChinese,
		Direction:     model.DirectionZhToEn,
		ResultJSON:    raw,
		ModelConfigID: cfg.ID,
	}); err != nil {
		return ZhToEnResponse{}, err
	}

	return ZhToEnResponse{ModelConfigID: cfg.ID, Result: result}, nil
}

// parseTranslation 解析中转英的 JSON 并做基础校验。
func parseTranslation(raw string) (model.LearnResults, error) {
	jsonStr := raw
	var t model.TranslationResult
	if err := json.Unmarshal([]byte(jsonStr), &t); err != nil {
		return model.LearnResults{}, fmt.Errorf("解析中转英结果失败: %w", err)
	}
	if len(t.Expressions) == 0 {
		return model.LearnResults{}, errors.New("中转英结果缺少 expressions")
	}
	// 校验 recommendation 指向某个 expression。
	if t.Recommendation == "" {
		t.Recommendation = t.Expressions[0].English
	}
	return model.LearnResults{Translations: &t}, nil
}

// GetWordDetail 复用单词历史中的最近一次结构化结果。
// 用于前端点击难点单词 / 排行单词时快速展示。
func (s *LearnService) GetWordDetail(ctx context.Context, word string) (EnToZhResponse, error) {
	word = strings.ToLower(strings.TrimSpace(word))
	if word == "" {
		return EnToZhResponse{}, errors.New("单词不能为空")
	}
	h, err := s.historyRepo.FindLatestWordResult(ctx, word)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return EnToZhResponse{}, repository.ErrNotFound
		}
		return EnToZhResponse{}, err
	}
	res, err := parseLearnResults(h.ResultJSON, model.InputTypeWord)
	if err != nil {
		return EnToZhResponse{}, err
	}
	return EnToZhResponse{InputType: model.InputTypeWord, Cached: true, ModelConfigID: h.ModelConfigID, Result: res}, nil
}
