// 与后端 model 对应的类型定义。

export type Provider = 'openai_compatible' | 'anthropic';
export type InputType = 'word' | 'phrase' | 'sentence' | 'chinese';
export type Direction = 'en_to_zh' | 'zh_to_en';

/** 统一响应信封。 */
export interface ApiEnvelope<T> {
  code: number;
  message: string;
  data?: T;
}

/** 模型配置（对外视图，API Key 已掩码）。 */
export interface ModelConfig {
  id: number;
  name: string;
  provider: Provider;
  base_url: string;
  model: string;
  api_key_masked: string;
  api_key_set: boolean;
  is_default: boolean;
  created_at: string;
  updated_at: string;
}

/** 新增/编辑配置的入参。 */
export interface ModelConfigInput {
  name: string;
  provider: Provider;
  base_url: string;
  model: string;
  api_key: string;
  is_default: boolean;
}

/** 配置测试结果。 */
export interface TestResult {
  ok: boolean;
  message: string;
}

/** 音标。 */
export interface Phonetic {
  notation: string;
  value: string;
}

/** 词性释义。 */
export interface PartOfSpeech {
  pos: string;
  definitions: string[];
}

/** 常见搭配。 */
export interface Collocation {
  phrase: string;
  meaning_cn: string;
}

/** 例句。 */
export interface Example {
  english: string;
  translation: string;
}

/** 单词结构化结果。 */
export interface WordResult {
  word: string;
  phonetics: Phonetic[];
  parts_of_speech: PartOfSpeech[];
  collocations: Collocation[];
  examples: Example[];
  synonyms: string[];
  antonyms: string[];
  confusables: string[];
}

/** 难点单词引用（可点击）。 */
export interface VocabRef {
  word: string;
  meaning_cn: string;
}

/** 短语/句子结构化结果。 */
export interface PhraseSentenceResult {
  input_type: InputType;
  translation: string;
  explanation: string;
  natural_forms: string[];
  grammar_notes: string[];
  examples: Example[];
  key_vocabulary: VocabRef[];
}

/** 中转英单条表达。 */
export interface Expression {
  english: string;
  meaning_cn: string;
  scenario: string;
  formality: string;
  naturalness: string;
  difference: string;
  example: string;
}

/** 中转英结果。 */
export interface TranslationResult {
  recommendation: string;
  reason: string;
  expressions: Expression[];
}

/** 学习结果信封。 */
export interface LearnResults {
  word?: WordResult;
  phrase_sentence?: PhraseSentenceResult;
  translations?: TranslationResult;
}

/** 英文解析响应。 */
export interface EnToZhResponse {
  input_type: InputType;
  cached: boolean;
  model_config_id: number;
  result: LearnResults;
}

/** 中转英响应。 */
export interface ZhToEnResponse {
  model_config_id: number;
  result: LearnResults;
}

/** 单词排行项。 */
export interface WordRankItem {
  word: string;
  query_count: number;
  last_queried_at: string;
}

/** 历史记录项。 */
export interface HistoryItem {
  id: number;
  input_text: string;
  input_type: string;
  direction: string;
  model_config_id: number;
  created_at: string;
}
