// Package service 实现业务逻辑，串联 handler、repository 与 llm。
package service

import (
	"unicode"

	"github.com/glm-impl/backend/internal/model"
)

// ClassifyEnInput 根据输入文本判断是单词、短语还是句子。
//
// 规则：
//   - 全部由拉丁字母与连字符组成、不含空格 -> word；
//   - 否则按 token（空白分隔）数量：1 个视为 word，含空格但无句末标点视为 phrase，
//     出现句末标点（.!?）视为 sentence。
//
// 这里采用确定性规则，避免额外的模型调用开销；对学习工具场景足够稳健。
func ClassifyEnInput(text string) model.InputType {
	t := normalizeWhitespace(text)
	if isChinese(t) {
		return model.InputTypeChinese
	}

	if t == "" {
		return model.InputTypeWord
	}

	// 单 token 且仅含字母/连字符：单词。
	tokens := splitTokens(t)
	if len(tokens) == 1 && isWordToken(tokens[0]) {
		return model.InputTypeWord
	}

	// 出现句末标点判定为句子。
	if endsWithSentencePunct(t) {
		return model.InputTypeSentence
	}

	// 其余多 token 输入视为短语。
	return model.InputTypePhrase
}

// isChinese 判断文本是否以 CJK 字符为主。
func isChinese(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if unicode.Is(unicode.Han, r) {
			return true
		}
	}
	return false
}

// splitTokens 按空白切分，忽略空 token。
func splitTokens(s string) []string {
	var out []string
	cur := []rune{}
	flush := func() {
		if len(cur) > 0 {
			out = append(out, string(cur))
			cur = cur[:0]
		}
	}
	for _, r := range s {
		if unicode.IsSpace(r) {
			flush()
			continue
		}
		cur = append(cur, r)
	}
	flush()
	return out
}

// isWordToken 判断一个 token 是否可视为单个英文单词。
// 允许字母、连字符、撇号（如 don't 的词条归一化前）。
func isWordToken(tok string) bool {
	if tok == "" {
		return false
	}
	for _, r := range tok {
		if !(unicode.IsLetter(r) || r == '-' || r == '\'') {
			return false
		}
	}
	return true
}

// endsWithSentencePunct 判断是否以句末标点结尾。
func endsWithSentencePunct(s string) bool {
	runes := []rune(s)
	for i := len(runes) - 1; i >= 0; i-- {
		r := runes[i]
		if unicode.IsSpace(r) {
			continue
		}
		return r == '.' || r == '!' || r == '?' || r == '。' || r == '！' || r == '？'
	}
	return false
}

// normalizeWhitespace 把多种空白折叠为单空格并去除首尾空白。
func normalizeWhitespace(s string) string {
	var out []rune
	prevSpace := false
	for _, r := range s {
		if unicode.IsSpace(r) {
			if !prevSpace {
				out = append(out, ' ')
				prevSpace = true
			}
			continue
		}
		out = append(out, r)
		prevSpace = false
	}
	// trim
	res := string(out)
	start, end := 0, len(res)
	for start < end && (res[start] == ' ') {
		start++
	}
	for end > start && (res[end-1] == ' ') {
		end--
	}
	return res[start:end]
}
