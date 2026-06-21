// API 客户端：封装 fetch，统一处理响应信封与错误。
import type {
  ApiEnvelope,
  EnToZhResponse,
  HistoryItem,
  ModelConfig,
  ModelConfigInput,
  TestResult,
  WordRankItem,
  ZhToEnResponse,
} from './types';

const BASE = '/api';

/** ApiError 携带后端返回的 code 与 message。 */
export class ApiError extends Error {
  code: number;
  status: number;
  constructor(message: string, code: number, status: number) {
    super(message);
    this.name = 'ApiError';
    this.code = code;
    this.status = status;
  }
}

async function request<T>(path: string, init?: RequestInit): Promise<T> {
  let resp: Response;
  try {
    resp = await fetch(`${BASE}${path}`, {
      headers: { 'Content-Type': 'application/json' },
      ...init,
    });
  } catch (e) {
    throw new ApiError('网络请求失败，请确认后端已启动', -1, 0);
  }

  let body: ApiEnvelope<T>;
  try {
    body = (await resp.json()) as ApiEnvelope<T>;
  } catch {
    throw new ApiError(`服务返回非 JSON（HTTP ${resp.status}）`, -1, resp.status);
  }

  if (!resp.ok || body.code !== 0) {
    const msg = body?.message || `请求失败（HTTP ${resp.status}）`;
    throw new ApiError(msg, body?.code ?? resp.status, resp.status);
  }
  return body.data as T;
}

// ---- 模型配置 ----

export const listConfigs = () => request<ModelConfig[]>('/model-configs');

export const createConfig = (input: ModelConfigInput) =>
  request<ModelConfig>('/model-configs', {
    method: 'POST',
    body: JSON.stringify(input),
  });

export const updateConfig = (id: number, input: ModelConfigInput) =>
  request<ModelConfig>(`/model-configs/${id}`, {
    method: 'PUT',
    body: JSON.stringify(input),
  });

export const deleteConfig = (id: number) =>
  request<{ id: number }>(`/model-configs/${id}`, { method: 'DELETE' });

export const setDefaultConfig = (id: number) =>
  request<{ id: number }>(`/model-configs/${id}/default`, { method: 'POST' });

export const testConfig = (id: number) =>
  request<TestResult>(`/model-configs/${id}/test`, { method: 'POST' });

// ---- 学习 ----

export const enToZh = (text: string, model_config_id: number, use_cache = true) =>
  request<EnToZhResponse>('/learn/en-to-zh', {
    method: 'POST',
    body: JSON.stringify({ text, model_config_id, use_cache }),
  });

export const zhToEn = (text: string, model_config_id: number) =>
  request<ZhToEnResponse>('/learn/zh-to-en', {
    method: 'POST',
    body: JSON.stringify({ text, model_config_id }),
  });

export const getWordDetail = (word: string) =>
  request<EnToZhResponse>(`/words/${encodeURIComponent(word)}`);

// ---- 排行与历史 ----

export const listWords = (limit = 100) =>
  request<WordRankItem[]>(`/words?limit=${limit}`);

export const listHistory = (limit = 100) =>
  request<HistoryItem[]>(`/history?limit=${limit}`);

// ---- 健康 ----

export const health = () => request<{ status: string }>('/health');
