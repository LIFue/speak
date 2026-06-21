// 模型配置 hook：拉取配置列表，识别当前已启用（默认）的配置。
//
// 设计：学习页不再单独选模型，改为在「模型配置」页用「启用」按钮
// 指定唯一启用的配置（后端复用 is_default 字段）。本 hook 暴露该 id。
import { useQuery } from '@tanstack/react-query';
import { listConfigs } from '../api/client';
import type { ModelConfig } from '../api/types';

export function useModelConfigs() {
  const query = useQuery({
    queryKey: ['model-configs'],
    queryFn: listConfigs,
  });

  const list = query.data ?? [];

  // 当前启用的配置 = is_default 的那一条。
  const active = list.find((c) => c.is_default) ?? null;

  return {
    configs: list,
    activeConfig: active,
    activeId: active?.id ?? 0,
    hasActive: active !== null,
    isLoading: query.isLoading,
    error: query.error,
    refetch: query.refetch,
  };
}

export type { ModelConfig };
