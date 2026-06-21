package service

import (
	"fmt"
	"strings"
)

// wordSchemaHint 描述单词结果 JSON 结构，供 system prompt 使用。
const wordSchemaHint = `返回形如下面的 JSON 对象：
{
  "word": "原词（小写）",
  "phonetics": [{"notation": "IPA", "value": "音标"}, ...],
  "parts_of_speech": [{"pos": "名词", "definitions": ["中文释义", "英文释义"]}, ...],
  "collocations": [{"phrase": "常见搭配", "meaning_cn": "中文含义"}],
  "examples": [{"english": "英文例句", "translation": "中文翻译"}],
  "synonyms": ["近义词"],
  "antonyms": ["反义词"],
  "confusables": ["易混词或易混点说明"]
}`

// phraseSentenceSchemaHint 描述短语/句子结果 JSON 结构。
const phraseSentenceSchemaHint = `返回形如下面的 JSON 对象：
{
  "input_type": "phrase 或 sentence",
  "translation": "整体中文翻译",
  "explanation": "对语义、用法的中文解释",
  "natural_forms": ["更地道自然的英文表达，如适用"],
  "grammar_notes": ["语法或用法难点说明"],
  "examples": [{"english": "英文例句", "translation": "中文翻译"}],
  "key_vocabulary": [{"word": "难点单词", "meaning_cn": "简短中文含义"}]
}`

// translationSchemaHint 描述中转英结果 JSON 结构。
const translationSchemaHint = `返回形如下面的 JSON 对象：
{
  "recommendation": "推荐表达的英文句子，必须等于 expressions 中某一项的 english",
  "reason": "推荐该表达的中文理由",
  "expressions": [
    {
      "english": "英文句子",
      "meaning_cn": "中文含义",
      "scenario": "适用场景",
      "formality": "casual / neutral / formal 之一",
      "naturalness": "自然度说明",
      "difference": "与其它表达的区别",
      "example": "一句相关例句（英文）"
    }
  ]
}`

// wordSystemPrompt 是单词学习的系统提示词。
const wordSystemPrompt = `你是一名专业的英语教学助手。用户会给你一个英语单词，请生成该单词的结构化学习卡片。`

// phraseSentenceSystemPrompt 是短语/句子学习的系统提示词。
const phraseSentenceSystemPrompt = `你是一名专业的英语教学助手。用户会给你一段英语短语或句子，请帮中国学习者深入理解它，并指出其中的难点单词。`

// translationSystemPrompt 是中转英的系统提示词。
const translationSystemPrompt = `你是一名专业的英语写作教练。用户会给你一句中文，请给出多种自然地道的英文表达，并解释它们之间的区别，最后给出一个推荐表达。`

// wordUserPrompt 构造查询单词时的用户提示。
func wordUserPrompt(word string) string {
	return fmt.Sprintf("请分析这个英语单词：%s", word)
}

// phraseSentenceUserPrompt 构造查询短语/句子时的用户提示。
func phraseSentenceUserPrompt(text, inputType string) string {
	return fmt.Sprintf("输入类型判定为：%s\n请分析这段英文：%s", inputType, text)
}

// translationUserPrompt 构造中转英时的用户提示。
func translationUserPrompt(text string) string {
	return fmt.Sprintf("请把下面的中文翻译成多种英文表达，并比较它们的区别：\n%s", text)
}

// joinNonEmpty 用顿号连接非空字符串，仅用于提示词拼接的可读性。
func joinNonEmpty(parts []string) string {
	var out []string
	for _, p := range parts {
		if strings.TrimSpace(p) != "" {
			out = append(out, strings.TrimSpace(p))
		}
	}
	return strings.Join(out, "、")
}
