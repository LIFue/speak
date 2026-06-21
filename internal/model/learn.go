package model

// LearnResults 是学习功能的结构化结果集合，用于在 handler 层按方向渲染。
//
// 单词、短语/句子、中转英三类结果共用同一 JSON 信封，便于前端统一处理。
type LearnResults struct {
	// Word 用于 en_to_zh 且 InputType == word。
	Word *WordResult `json:"word,omitempty"`
	// PhraseSentence 用于 en_to_zh 且 InputType 为 phrase 或 sentence。
	PhraseSentence *PhraseSentenceResult `json:"phrase_sentence,omitempty"`
	// Translations 用于 zh_to_en。
	Translations *TranslationResult `json:"translations,omitempty"`
}

// WordResult 是单个英文单词的结构化学习结果。
type WordResult struct {
	Word        string         `json:"word"`
	Phonetics   []Phonetic     `json:"phonetics"`
	PartsOfSpeech []PartOfSpeech `json:"parts_of_speech"`
	Collocations []Collocation  `json:"collocations"`
	Examples    []Example      `json:"examples"`
	Synonyms    []string       `json:"synonyms"`
	Antonyms    []string       `json:"antonyms"`
	Confusables []string       `json:"confusables"`
}

// Phonetic 是音标记录。
type Phonetic struct {
	Notation string `json:"notation"` // 例如 "IPA"、"US"、"UK"
	Value    string `json:"value"`
}

// PartOfSpeech 是词性及其对应释义。
type PartOfSpeech struct {
	POS         string   `json:"pos"` // 例如 "noun"、"verb"
	Definitions []string `json:"definitions"`
}

// Collocation 是常见搭配。
type Collocation struct {
	Phrase    string `json:"phrase"`
	MeaningCN string `json:"meaning_cn"`
}

// Example 是例句及其翻译。
type Example struct {
	English    string `json:"english"`
	Translation string `json:"translation"`
}

// PhraseSentenceResult 是短语或句子的结构化学习结果。
type PhraseSentenceResult struct {
	InputType     InputType  `json:"input_type"`
	Translation   string     `json:"translation"`
	Explanation   string     `json:"explanation"`
	NaturalForms  []string   `json:"natural_forms"`
	GrammarNotes  []string   `json:"grammar_notes"`
	Examples      []Example  `json:"examples"`
	KeyVocabulary []VocabRef `json:"key_vocabulary"`
}

// VocabRef 是一个可点击的难点单词引用。
type VocabRef struct {
	Word      string `json:"word"`
	MeaningCN string `json:"meaning_cn"`
}

// TranslationResult 是中转英的多表达结果。
type TranslationResult struct {
	Recommendation   string         `json:"recommendation"` // 对应 Expressions 中某一项的 English
	Reason           string         `json:"reason"`
	Expressions      []Expression   `json:"expressions"`
}

// Expression 是中转英的一条候选表达。
type Expression struct {
	English       string `json:"english"`
	MeaningCN     string `json:"meaning_cn"`
	Scenario      string `json:"scenario"`
	Formality     string `json:"formality"` // 例如 "casual"、"neutral"、"formal"
	Naturalness   string `json:"naturalness"`
	Difference    string `json:"difference"`
	Example       string `json:"example"`
}
