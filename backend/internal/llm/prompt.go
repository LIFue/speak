package llm

import (
	"strings"
	"unicode"
)

// buildJSONSystemPrompt 把业务 systemPrompt 与 schemaHint 拼装成
// 一段要求模型严格输出 JSON 的系统提示词。
func buildJSONSystemPrompt(systemPrompt, schemaHint string) string {
	var b strings.Builder
	b.WriteString(systemPrompt)
	b.WriteString("\n\n")
	b.WriteString("【输出要求】\n")
	b.WriteString("- 你只能输出一个合法的 JSON 对象，不要输出任何额外文字、解释或 Markdown 代码块。\n")
	b.WriteString("- JSON 必须能被标准 JSON 解析器解析，所有字符串值都需要用中文回答，例句使用自然地道的英文。\n")
	b.WriteString("- 不要使用注释，不要使用尾随逗号。\n")
	if strings.TrimSpace(schemaHint) != "" {
		b.WriteString("\n【JSON 结构说明】\n")
		b.WriteString(schemaHint)
		b.WriteString("\n")
	}
	b.WriteString("\n再次强调：只输出 JSON 本身，不要包含 ```json 包裹或任何说明性文字。")
	return b.String()
}

// joinURL 把 baseURL 与 path 合并，保证只含一个拼接斜杠，并兼容
// base_url 中带或不带末尾斜杠、path 中带或不带前导斜杠的情况。
func joinURL(baseURL, path string) string {
	base := strings.TrimRight(baseURL, "/")
	p := strings.TrimLeft(path, "/")
	return base + "/" + p
}

// resolveOpenAIPath 根据已知的版本段，决定要追加到 base_url 的 chat/completions 路径。
//
// 不同服务的 base_url 约定不同：
//   - OpenAI 官方：https://api.openai.com/v1         （含 /v1）
//   - GLM (智谱)：  https://open.bigmodel.cn/api/paas/v4 （含 /v4）
//   - Ollama/裸 host：http://localhost:11434         （不含版本段）
//
// 规则：若 base_url 末尾是形如 /vN 的版本段，则只追加 /chat/completions；
// 否则视为裸 host，补全 /v1/chat/completions（OpenAI 兼容默认）。
// 这样可避免 base_url 已含 /v4 时又拼出 /v4/v1/... 的重复版本段导致 404。
func resolveOpenAIPath(baseURL string) string {
	if hasVersionSegment(baseURL) {
		return "/chat/completions"
	}
	return "/v1/chat/completions"
}

// resolveAnthropicPath 同理处理 Anthropic 的 /v1/messages 路径。
// 若 base_url 已含 /v1 等版本段，则只追加 /messages；否则补 /v1/messages。
func resolveAnthropicPath(baseURL string) string {
	if hasVersionSegment(baseURL) {
		return "/messages"
	}
	return "/v1/messages"
}

// hasVersionSegment 判断 URL 末尾路径段是否形如 v1、v4、v2 等版本段。
func hasVersionSegment(baseURL string) bool {
	base := strings.TrimRight(baseURL, "/")
	if base == "" {
		return false
	}
	idx := strings.LastIndex(base, "/")
	last := base[idx+1:]
	if len(last) < 2 || last[0] != 'v' {
		return false
	}
	for _, r := range last[1:] {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

// ExtractAndClean 综合处理模型返回文本：去除 ```json 代码块包裹，
// 截取首个完整 JSON 对象，并去除首尾空白，返回可被直接解析的 JSON 文本。
//
// 这是 service 层解析模型输出前的统一清洗入口。
func ExtractAndClean(raw string) string {
	cleaned := extractFencedJSON(raw)
	cleaned = trimToJSONObject(cleaned)
	cleaned = strings.TrimSpace(cleaned)
	return cleaned
}

// trimSpaceRunes 去除首尾空白（按 rune）。
func trimSpaceRunes(s string) string {
	return strings.TrimFunc(s, unicode.IsSpace)
}
