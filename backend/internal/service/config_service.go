package service

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/glm-impl/backend/internal/llm"
	"github.com/glm-impl/backend/internal/model"
	"github.com/glm-impl/backend/internal/repository"
)

// ConfigService 负责模型配置的增删改查与测试。
type ConfigService struct {
	repo *repository.ModelConfigRepo
	llm  llm.Client
}

// NewConfigService 构造一个 ConfigService。
func NewConfigService(repo *repository.ModelConfigRepo, client llm.Client) *ConfigService {
	return &ConfigService{repo: repo, llm: client}
}

// ConfigInput 是新增/编辑配置的入参（handler 层负责掩码处理）。
type ConfigInput struct {
	Name      string `json:"name" binding:"required"`
	Provider  string `json:"provider" binding:"required"`
	BaseURL   string `json:"base_url" binding:"required"`
	Model     string `json:"model" binding:"required"`
	APIKey    string `json:"api_key"`
	IsDefault bool   `json:"is_default"`
}

// ConfigPublic 是对外返回的配置视图，API Key 已掩码。
type ConfigPublic struct {
	ID           int64          `json:"id"`
	Name         string         `json:"name"`
	Provider     model.Provider `json:"provider"`
	BaseURL      string         `json:"base_url"`
	Model        string         `json:"model"`
	APIKeyMasked string         `json:"api_key_masked"`
	APIKeySet    bool           `json:"api_key_set"`
	IsDefault    bool           `json:"is_default"`
	CreatedAt    string         `json:"created_at"`
	UpdatedAt    string         `json:"updated_at"`
}

// toPublic 把内部配置转为对外视图，掩码 API Key。
func toPublic(c model.ModelConfig) ConfigPublic {
	return ConfigPublic{
		ID:           c.ID,
		Name:         c.Name,
		Provider:     c.Provider,
		BaseURL:      c.BaseURL,
		Model:        c.Model,
		APIKeyMasked: c.MaskedAPIKey(),
		APIKeySet:    c.APIKeySet,
		IsDefault:    c.IsDefault,
		CreatedAt:    c.CreatedAt.Format("2006-01-02 15:04:05"),
		UpdatedAt:    c.UpdatedAt.Format("2006-01-02 15:04:05"),
	}
}

// validateInput 校验输入字段。
func validateProvider(p string) error {
	switch model.Provider(p) {
	case model.ProviderOpenAICompatible, model.ProviderAnthropic:
		return nil
	default:
		return fmt.Errorf("provider 必须是 openai_compatible 或 anthropic")
	}
}

// List 返回全部配置（API Key 已掩码）。
func (s *ConfigService) List(ctx context.Context) ([]ConfigPublic, error) {
	items, err := s.repo.List(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]ConfigPublic, 0, len(items))
	for _, c := range items {
		out = append(out, toPublic(c))
	}
	return out, nil
}

// Create 新增配置。
func (s *ConfigService) Create(ctx context.Context, in ConfigInput) (ConfigPublic, error) {
	if err := validateProvider(in.Provider); err != nil {
		return ConfigPublic{}, err
	}
	if strings.TrimSpace(in.APIKey) == "" {
		return ConfigPublic{}, errors.New("api_key 不能为空")
	}
	created, err := s.repo.Create(ctx, model.ModelConfig{
		Name:      in.Name,
		Provider:  model.Provider(in.Provider),
		BaseURL:   in.BaseURL,
		Model:     in.Model,
		APIKey:    in.APIKey,
		IsDefault: in.IsDefault,
	})
	if err != nil {
		return ConfigPublic{}, err
	}
	return toPublic(created), nil
}

// Update 更新配置。
// 若 api_key 为空字符串，则保留原 key（不更新）。
func (s *ConfigService) Update(ctx context.Context, id int64, in ConfigInput) (ConfigPublic, error) {
	if err := validateProvider(in.Provider); err != nil {
		return ConfigPublic{}, err
	}
	updateAPIKey := strings.TrimSpace(in.APIKey) != ""
	updated, err := s.repo.Update(ctx, id, model.ModelConfig{
		Name:     in.Name,
		Provider: model.Provider(in.Provider),
		BaseURL:  in.BaseURL,
		Model:    in.Model,
		APIKey:   in.APIKey,
	}, updateAPIKey)
	if err != nil {
		return ConfigPublic{}, err
	}
	if in.IsDefault {
		if err := s.repo.SetDefault(ctx, id); err != nil {
			return ConfigPublic{}, err
		}
		updated, _ = s.repo.Get(ctx, id)
	}
	return toPublic(updated), nil
}

// Delete 删除配置。
func (s *ConfigService) Delete(ctx context.Context, id int64) error {
	return s.repo.Delete(ctx, id)
}

// SetDefault 设置默认配置。
func (s *ConfigService) SetDefault(ctx context.Context, id int64) error {
	return s.repo.SetDefault(ctx, id)
}

// TestResult 是测试配置的结果。
type TestResult struct {
	OK      bool   `json:"ok"`
	Message string `json:"message"`
}

// Test 用指定配置发起一次最小模型调用，返回是否可用。
func (s *ConfigService) Test(ctx context.Context, id int64) (TestResult, error) {
	cfg, err := s.repo.Get(ctx, id)
	if err != nil {
		return TestResult{}, err
	}
	// 用一个最小提示词测试连通性。
	reply, err := s.llm.GenerateJSON(ctx, cfg,
		"你是测试助手。",
		"请只回复一个 JSON 对象：{\"ok\": true}",
		`返回 {"ok": true}`)
	if err != nil {
		return TestResult{OK: false, Message: fmt.Sprintf("调用失败：%v", err)}, nil
	}
	if reply == "" {
		return TestResult{OK: false, Message: "模型返回为空"}, nil
	}
	return TestResult{OK: true, Message: "配置可用，模型已正常响应"}, nil
}

// TestInput 用未落库的临时配置直接测试，便于新增前先验证。
func (s *ConfigService) TestInput(ctx context.Context, in ConfigInput) (TestResult, error) {
	if err := validateProvider(in.Provider); err != nil {
		return TestResult{}, err
	}
	cfg := model.ModelConfig{
		Name:     in.Name,
		Provider: model.Provider(in.Provider),
		BaseURL:  in.BaseURL,
		Model:    in.Model,
		APIKey:   in.APIKey,
	}
	// 若未填 key，尝试用已存在同名/同 base+model 的 key？为简单起见，要求必须填。
	if strings.TrimSpace(cfg.APIKey) == "" {
		return TestResult{}, errors.New("api_key 不能为空")
	}
	res, err := s.TestConfigModel(ctx, cfg)
	return res, err
}

// TestConfigModel 用给定配置发起最小调用。
func (s *ConfigService) TestConfigModel(ctx context.Context, cfg model.ModelConfig) (TestResult, error) {
	reply, err := s.llm.GenerateJSON(ctx, cfg,
		"你是测试助手。",
		"请只回复一个 JSON 对象：{\"ok\": true}",
		`返回 {"ok": true}`)
	if err != nil {
		return TestResult{OK: false, Message: fmt.Sprintf("调用失败：%v", err)}, nil
	}
	if reply == "" {
		return TestResult{OK: false, Message: "模型返回为空"}, nil
	}
	return TestResult{OK: true, Message: "配置可用，模型已正常响应"}, nil
}
