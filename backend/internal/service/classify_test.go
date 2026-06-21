package service_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/glm-impl/backend/internal/model"
	"github.com/glm-impl/backend/internal/service"
)

func TestClassifyEnInput(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want model.InputType
	}{
		{"单词", "apple", model.InputTypeWord},
		{"带连字符单词", "well-known", model.InputTypeWord},
		{"带撇号单词", "don't", model.InputTypeWord},
		{"短语", "make up", model.InputTypePhrase},
		{"长短语", "a piece of cake", model.InputTypePhrase},
		{"句子带句号", "I love apples.", model.InputTypeSentence},
		{"句子带问号", "How are you?", model.InputTypeSentence},
		{"句子带感叹号", "What a pity!", model.InputTypeSentence},
		{"中文", "我喜欢苹果", model.InputTypeChinese},
		{"带前后空白", "  apple  ", model.InputTypeWord},
		{"大写单词", "Apple", model.InputTypeWord},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := service.ClassifyEnInput(tc.in)
			require.Equal(t, tc.want, got, "输入: %q", tc.in)
		})
	}
}
