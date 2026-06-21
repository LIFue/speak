package model

import "time"

// Provider 标识大模型服务的类型。
type Provider string

const (
	ProviderOpenAICompatible Provider = "openai_compatible"
	ProviderAnthropic        Provider = "anthropic"
)

// ModelConfig 是一个完整的模型服务配置。
//
// 注意：API Key 仅在后端与 SQLite 中以明文存在；对外返回时必须使用
// ModelConfigPublic，对其中的 API Key 做掩码处理。
type ModelConfig struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Provider  Provider  `json:"provider"`
	BaseURL   string    `json:"base_url"`
	Model     string    `json:"model"`
	APIKey    string    `json:"-"`            // 对 JSON 输出隐藏，避免误用
	APIKeySet bool      `json:"api_key_set"`  // 是否已设置 API Key（掩码时不暴露具体值）
	IsDefault bool      `json:"is_default"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// MaskedAPIKey 返回掩码后的 API Key，便于调试与列表展示，不泄露明文。
// 例如 "sk-abcd1234..." -> "sk-ab...34..."
func (c ModelConfig) MaskedAPIKey() string {
	return MaskKey(c.APIKey)
}

// MaskKey 对 API Key 做掩码处理。
func MaskKey(key string) string {
	if key == "" {
		return ""
	}
	runes := []rune(key)
	n := len(runes)
	switch {
	case n <= 4:
		return "****"
	case n <= 12:
		return string(runes[:2]) + "..." + string(runes[n-2:])
	default:
		return string(runes[:5]) + "..." + string(runes[n-4:])
	}
}

// WordStat 记录单个英文单词的查询统计。
type WordStat struct {
	Word          string    `json:"word"`
	QueryCount    int64     `json:"query_count"`
	LastQueriedAt time.Time `json:"last_queried_at"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// Direction 标识查询方向。
type Direction string

const (
	DirectionEnToZh Direction = "en_to_zh"
	DirectionZhToEn Direction = "zh_to_en"
)

// InputType 标识输入内容的类型。
type InputType string

const (
	InputTypeWord     InputType = "word"
	InputTypePhrase   InputType = "phrase"
	InputTypeSentence InputType = "sentence"
	InputTypeChinese  InputType = "chinese"
)

// QueryHistory 是一次查询的完整记录。
type QueryHistory struct {
	ID            int64     `json:"id"`
	InputText     string    `json:"input_text"`
	InputType     InputType `json:"input_type"`
	Direction     Direction `json:"direction"`
	ResultJSON    string    `json:"result_json"`
	ModelConfigID int64     `json:"model_config_id"`
	CreatedAt     time.Time `json:"created_at"`
}
