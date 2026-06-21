// 单词排行页：按查询次数展示，点击单词查看详情。
import { useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import { listWords } from '../api/client';
import { useModelConfigs } from '../hooks/useModelConfigs';
import { WordDetailDrawer } from '../components/WordDetailDrawer';
import { Badge, Card, EmptyState, ErrorState, Loading } from '../components/ui';

export function WordsRankingPage() {
  const { activeId } = useModelConfigs();
  const [drawerWord, setDrawerWord] = useState<string | null>(null);

  const query = useQuery({
    queryKey: ['words-ranking'],
    queryFn: () => listWords(100),
  });

  return (
    <div className="space-y-5">
      <div>
        <h1 className="text-xl font-semibold">单词排行</h1>
        <p className="mt-1 text-sm text-text-muted">
          按查询次数排序，点击单词可查看其结构化学习卡片。
        </p>
      </div>

      {query.isLoading && <Loading />}
      {query.isError && (
        <ErrorState
          message={(query.error as Error).message}
          onRetry={() => query.refetch()}
        />
      )}

      {!query.isLoading && !query.isError && (
        <>
          {(!query.data || query.data.length === 0) ? (
            <EmptyState
              title="还没有单词被查询过"
              hint="去「英文解析」页查询单词，这里会累计排行。"
              icon="🏆"
            />
          ) : (
            <Card className="divide-y divide-border">
              {query.data.map((w, i) => (
                <button
                  key={w.word}
                  onClick={() => setDrawerWord(w.word)}
                  className="flex w-full items-center justify-between px-4 py-3 text-left transition-colors hover:bg-surface-2"
                >
                  <div className="flex items-center gap-3">
                    <span
                      className={`flex h-7 w-7 items-center justify-center rounded-full text-xs font-semibold ${
                        i < 3
                          ? 'bg-primary text-white'
                          : 'bg-surface-2 text-text-muted'
                      }`}
                    >
                      {i + 1}
                    </span>
                    <span className="font-medium text-text">{w.word}</span>
                  </div>
                  <div className="flex items-center gap-3 text-sm text-text-muted">
                    <span>最近查询 {w.last_queried_at}</span>
                    <Badge color="primary">查询 {w.query_count} 次</Badge>
                  </div>
                </button>
              ))}
            </Card>
          )}
        </>
      )}

      {drawerWord && (
        <WordDetailDrawer
          word={drawerWord}
          modelConfigId={activeId}
          onClose={() => setDrawerWord(null)}
        />
      )}
    </div>
  );
}
