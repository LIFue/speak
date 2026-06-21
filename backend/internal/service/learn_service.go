package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/glm-impl/backend/internal/llm"
	"github.com/glm-impl/backend/internal/model"
	"github.com/glm-impl/backend/internal/repository"
)

// LearnService 封装英文学习相关的业务逻辑。
type LearnService struct {
	historyRepo *repository.QueryHistoryRepo
	wordRepo    *repository.WordStatRepo
	configRepo  *repository.ModelConfigRepo
	llm         llm.Client
}

// NewLearnService 构造一个 LearnService。
func NewLearnService(historyRepo *repository.QueryHistoryRepo, wordRepo *repository.WordStatRepo, configRepo *repository.ModelConfigRepo, client llm.Client) *LearnService {
	return &LearnService{
		historyRepo: historyRepo,
		wordRepo:    wordRepo,
		configRepo:  configRepo,
		llm:         client,
	}
}

// EnToZhRequest 是英文转中文的请求参数。
type EnToZhRequest struct {
	Text          string `json:"text" binding:"required"`
	ModelConfigID int64  `json:"model_config_id"`
	// UseCache 为 true 时，若该单词已有历史结果则复用，但仍累加查询次数。
	UseCache bool `json:"use_cache"`
}

// EnToZhResponse 是英文转中文的响应。
type EnToZhResponse struct {
	InputType     model.InputType  `json:"input_type"`
	Cached        bool             `json:"cached"`
	ModelConfigID int64            `json:"model_config_id"`
	Result        model.LearnResults `json:"result"`
}

// EnToZh 执行英文转中文学习。
func (s *LearnService) EnToZh(ctx context.Context, req EnToZhRequest) (EnToZhResponse, error) {
	text := strings.TrimSpace(req.Text)
	if text == "" {
		return EnToZhResponse{}, errors.New("输入不能为空")
	}

	cfg, err := s.resolveConfig(ctx, req.ModelConfigID)
	if err != nil {
		return EnToZhResponse{}, err
	}

	inputType := ClassifyEnInput(text)

	// 单词统一小写作为排行 key。
	wordKey := strings.ToLower(text)
	if inputType == model.InputTypeWord {
		// 复用最近一次结构化结果（可选）。
		if req.UseCache {
			if cached, err := s.historyRepo.FindLatestWordResult(ctx, wordKey); err == nil {
				// 累加查询次数并返回缓存。
				if err := s.wordRepo.Increment(ctx, wordKey); err != nil {
					return EnToZhResponse{}, err
				}
				// 也写入一条历史。
				if _, err := s.historyRepo.Create(ctx, model.QueryHistory{
					InputText:     wordKey,
					InputType:     model.InputTypeWord,
					Direction:     model.DirectionEnToZh,
					ResultJSON:    cached.ResultJSON,
					ModelConfigID: cfg.ID,
				}); err != nil {
					return EnToZhResponse{}, err
				}
				res, parseErr := parseLearnResults(cached.ResultJSON, inputType)
				if parseErr != nil {
					return EnToZhResponse{}, parseErr
				}
				return EnToZhResponse{InputType: inputType, Cached: true, ModelConfigID: cfg.ID, Result: res}, nil
			}
		}
	}

	// 调用模型生成结构化结果。
	result, rawJSON, err := s.generateEnToZh(ctx, cfg, text, inputType)
	if err != nil {
		return EnToZhResponse{}, err
	}

	// 落库：历史 + 单词排行（仅单词计入排行）。
	histInput := text
	if inputType == model.InputTypeWord {
		histInput = wordKey
	}
	if _, err := s.historyRepo.Create(ctx, model.QueryHistory{
		InputText:     histInput,
		InputType:     inputType,
		Direction:     model.DirectionEnToZh,
		ResultJSON:    rawJSON,
		ModelConfigID: cfg.ID,
	}); err != nil {
		return EnToZhResponse{}, err
	}
	if inputType == model.InputTypeWord {
		if err := s.wordRepo.Increment(ctx, wordKey); err != nil {
			return EnToZhResponse{}, err
		}
	}

	return EnToZhResponse{InputType: inputType, Cached: false, ModelConfigID: cfg.ID, Result: result}, nil
}

// generateEnToZh 根据输入类型选择 prompt，并带一次失败重试地生成结果。
func (s *LearnService) generateEnToZh(ctx context.Context, cfg model.ModelConfig, text string, inputType model.InputType) (model.LearnResults, string, error) {
	var systemPrompt, userPrompt, schema string
	switch inputType {
	case model.InputTypeWord:
		systemPrompt = wordSystemPrompt
		userPrompt = wordUserPrompt(text)
		schema = wordSchemaHint
	case model.InputTypeSentence, model.InputTypePhrase:
		systemPrompt = phraseSentenceSystemPrompt
		userPrompt = phraseSentenceUserPrompt(text, string(inputType))
		schema = phraseSentenceSchemaHint
	default:
		// 中文等异常输入，按短语处理。
		systemPrompt = phraseSentenceSystemPrompt
		userPrompt = phraseSentenceUserPrompt(text, string(model.InputTypePhrase))
		schema = phraseSentenceSchemaHint
	}

	raw, err := callLLMWithRetry(ctx, s.llm, cfg, systemPrompt, userPrompt, schema)
	if err != nil {
		return model.LearnResults{}, "", err
	}

	results, err := parseLearnResults(raw, inputType)
	if err != nil {
		return model.LearnResults{}, "", err
	}
	return results, raw, nil
}

// parseLearnResults 解析模型返回 JSON 为 LearnResults，并做基础校验。
func parseLearnResults(raw string, inputType model.InputType) (model.LearnResults, error) {
	jsonStr := llm.ExtractAndClean(raw)
	switch inputType {
	case model.InputTypeWord:
		var w model.WordResult
		if err := json.Unmarshal([]byte(jsonStr), &w); err != nil {
			return model.LearnResults{}, fmt.Errorf("解析单词结果失败: %w", err)
		}
		if w.Word == "" {
			return model.LearnResults{}, errors.New("单词结果缺少 word 字段")
		}
		return model.LearnResults{Word: &w}, nil
	default:
		var ps model.PhraseSentenceResult
		if err := json.Unmarshal([]byte(jsonStr), &ps); err != nil {
			return model.LearnResults{}, fmt.Errorf("解析短语/句子结果失败: %w", err)
		}
		if ps.Translation == "" && ps.Explanation == "" {
			return model.LearnResults{}, errors.New("短语/句子结果缺少 translation 与 explanation")
		}
		ps.InputType = inputType
		return model.LearnResults{PhraseSentence: &ps}, nil
	}
}

// resolveConfig 选择请求要使用的配置：显式指定 > 默认 > 报错。
func (s *LearnService) resolveConfig(ctx context.Context, id int64) (model.ModelConfig, error) {
	if id > 0 {
		c, err := s.configRepo.Get(ctx, id)
		if err != nil {
			return model.ModelConfig{}, fmt.Errorf("指定的模型配置不存在: %w", err)
		}
		return c, nil
	}
	c, err := s.configRepo.GetDefault(ctx)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return model.ModelConfig{}, errors.New("尚未配置默认模型，请先在『模型配置』页新增并设为默认")
		}
		return model.ModelConfig{}, err
	}
	return c, nil
}
