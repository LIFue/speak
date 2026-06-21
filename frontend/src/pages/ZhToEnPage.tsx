// 中文转英文页：输入中文，返回多种英文表达及区别。
//
// 模型不在本页选择：使用「模型配置」页中已启用（默认）的模型。
import { useState } from 'react';
import { useMutation } from '@tanstack/react-query';
import { zhToEn } from '../api/client';
import type { ZhToEnResponse } from '../api/types';
import { useModelConfigs } from '../hooks/useModelConfigs';
import { TranslationView } from '../components/results/TranslationView';
import { Button, Card, EmptyState, ErrorState, Loading } from '../components/ui';

export function ZhToEnPage() {
  const { activeId, hasActive } = useModelConfigs();
  const [text, setText] = useState('');
  const [result, setResult] = useState<ZhToEnResponse | null>(null);

  const mutation = useMutation({
    mutationFn: () => zhToEn(text.trim(), activeId),
    onSuccess: setResult,
  });

  const handleSubmit = () => {
    if (!text.trim() || !hasActive) return;
    setResult(null);
    mutation.mutate();
  };

  return (
    <div className="space-y-5">
      <div>
        <h1 className="text-xl font-semibold">中文转英文</h1>
        <p className="mt-1 text-sm text-text-muted">
          输入中文，获取多种自然地道的英文表达，并解释它们之间的区别。
        </p>
      </div>

      <Card className="p-4">
        <div className="flex flex-col gap-3 sm:flex-row sm:items-center">
          <input
            value={text}
            onChange={(e) => setText(e.target.value)}
            onKeyDown={(e) => e.key === 'Enter' && handleSubmit()}
            placeholder="例如：对不起 / 我对此感到遗憾"
            className="flex-1 rounded-md border border-border bg-bg px-3 py-2 text-text outline-none focus:border-primary"
          />
          <Button
            onClick={handleSubmit}
            disabled={!text.trim() || !hasActive || mutation.isPending}
          >
            {mutation.isPending ? '翻译中…' : '翻译'}
          </Button>
        </div>
        {!hasActive && (
          <p className="mt-2 text-xs text-warning">
            尚未启用模型，请先到「模型配置」页启用一个配置。
          </p>
        )}
      </Card>

      {mutation.isPending && <Loading label="模型生成多种表达中…" />}
      {mutation.isError && !mutation.isPending && (
        <ErrorState
          message={(mutation.error as Error).message}
          onRetry={handleSubmit}
        />
      )}

      {!mutation.isPending && !mutation.isError && !result && (
        <EmptyState
          title="输入中文获取多种英文表达"
          hint="系统会给出推荐表达，并说明不同表达在场景、正式度上的区别。"
          icon="🔄"
        />
      )}

      {result?.result.translations && (
        <TranslationView data={result.result.translations} />
      )}
    </div>
  );
}
