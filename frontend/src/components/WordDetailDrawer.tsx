// 单词详情侧栏：点击难点单词/排行单词时打开，展示该词的结构化结果。
import { useEffect, useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import { enToZh, getWordDetail } from '../api/client';
import { WordResultView } from './results/WordResultView';
import { Button, ErrorState, Loading, Spinner } from './ui';

export function WordDetailDrawer({
  word,
  modelConfigId,
  onClose,
}: {
  word: string;
  modelConfigId: number;
  onClose: () => void;
}) {
  const [liveWord, setLiveWord] = useState<string | null>(null);
  const normalizedWord = word.toLowerCase();
  const liveQuery = liveWord === word;

  // 优先取已缓存的历史结果；若用户要求，则发起新查询。
  const cached = useQuery({
    queryKey: ['word-detail', normalizedWord],
    queryFn: () => getWordDetail(normalizedWord),
    enabled: !liveQuery,
    retry: false,
  });

  const live = useQuery({
    queryKey: ['word-live', normalizedWord],
    queryFn: async () => {
      const res = await enToZh(word, modelConfigId, false);
      return res;
    },
    enabled: liveQuery,
    retry: false,
  });

  // 关闭 ESC。
  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if (e.key === 'Escape') onClose();
    };
    window.addEventListener('keydown', onKey);
    return () => window.removeEventListener('keydown', onKey);
  }, [onClose]);

  const renderBody = () => {
    if (liveQuery) {
      if (live.isLoading) return <Loading label="正在查询…" />;
      if (live.error)
        return (
          <ErrorState
            message={(live.error as Error).message}
            onRetry={() => live.refetch()}
          />
        );
      if (live.data?.result.word)
        return <WordResultView data={live.data.result.word} />;
      return <ErrorState message="未获取到单词结果" />;
    }

    if (cached.isLoading) return <Loading label="加载历史结果…" />;
    if (cached.error || !cached.data?.result.word) {
      return (
        <div className="space-y-3">
          <p className="text-sm text-text-muted">
            该单词暂无历史结果，可选择立即查询。
          </p>
          <Button onClick={() => setLiveWord(word)} disabled={modelConfigId === 0}>
            {modelConfigId === 0 ? '请先选择模型' : '立即查询'}
          </Button>
        </div>
      );
    }
    return <WordResultView data={cached.data.result.word} />;
  };

  return (
    <div className="fixed inset-0 z-50 flex justify-end">
      {/* 遮罩 */}
      <div
        className="absolute inset-0 bg-black/40"
        onClick={onClose}
        aria-hidden="true"
      />
      {/* 抽屉 */}
      <aside className="relative flex h-full w-full max-w-xl flex-col border-l border-border bg-surface shadow-xl">
        <header className="flex items-center justify-between border-b border-border px-5 py-4">
          <h2 className="flex items-center gap-2 text-lg font-semibold">
            <span className="text-primary">{word}</span>
            <span className="text-sm font-normal text-text-muted">单词详情</span>
          </h2>
          <button
            onClick={onClose}
            className="rounded-md p-1.5 text-text-muted hover:bg-surface-2 hover:text-text"
            aria-label="关闭"
          >
            <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round">
              <path d="M18 6L6 18M6 6l12 12" />
            </svg>
          </button>
        </header>

        <div className="flex-1 overflow-y-auto p-5">
          {renderBody()}
        </div>

        {/* 底部：重新查询按钮 */}
        <footer className="border-t border-border px-5 py-3">
          {!liveQuery && (
            <Button
              variant="secondary"
              onClick={() => setLiveWord(word)}
              disabled={modelConfigId === 0 || live.isFetching}
              className="w-full"
            >
              {live.isFetching && <Spinner className="h-4 w-4" />}
              {live.isFetching ? '查询中…' : '用模型重新查询该词'}
            </Button>
          )}
        </footer>
      </aside>
    </div>
  );
}
