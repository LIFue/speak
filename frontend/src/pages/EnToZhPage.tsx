// 英文解析页：输入英文单词/短语/句子，展示结构化学习结果。
//
// 模型不在本页选择：使用「模型配置」页中已启用（默认）的模型。
import { useState } from 'react';
import { useMutation } from '@tanstack/react-query';
import { enToZh } from '../api/client';
import type { EnToZhResponse } from '../api/types';
import { useModelConfigs } from '../hooks/useModelConfigs';
import { WordResultView } from '../components/results/WordResultView';
import { PhraseSentenceView } from '../components/results/PhraseSentenceView';
import { WordDetailDrawer } from '../components/WordDetailDrawer';
import { Button, Card, EmptyState, ErrorState, Loading } from '../components/ui';

export function EnToZhPage() {
  const { activeId, hasActive, isLoading: cfgLoading } = useModelConfigs();
  const [text, setText] = useState('');
  const [result, setResult] = useState<EnToZhResponse | null>(null);
  const [drawerWord, setDrawerWord] = useState<string | null>(null);

  const mutation = useMutation({
    mutationFn: () => enToZh(text.trim(), activeId, true),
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
        <h1 className="text-xl font-semibold">英文解析</h1>
        <p className="mt-1 text-sm text-text-muted">
          输入英文单词、短语或句子，获取音标、释义、例句与难点单词。
        </p>
      </div>

      {/* 输入区 */}
      <Card className="p-4">
        <div className="flex flex-col gap-3 sm:flex-row sm:items-center">
          <input
            value={text}
            onChange={(e) => setText(e.target.value)}
            onKeyDown={(e) => e.key === 'Enter' && handleSubmit()}
            placeholder="例如：apple / make up / I love apples."
            className="flex-1 rounded-md border border-border bg-bg px-3 py-2 text-text outline-none focus:border-primary"
          />
          <Button
            onClick={handleSubmit}
            disabled={!text.trim() || !hasActive || mutation.isPending}
          >
            {mutation.isPending ? '解析中…' : '解析'}
          </Button>
        </div>
        {cfgLoading && (
          <p className="mt-2 text-xs text-text-muted">正在加载模型配置…</p>
        )}
        {!cfgLoading && !hasActive && (
          <p className="mt-2 text-xs text-warning">
            尚未启用模型，请先到「模型配置」页启用一个配置。
          </p>
        )}
      </Card>

      {/* 结果区 */}
      {mutation.isPending && <Loading label="模型解析中，请稍候…" />}
      {mutation.isError && !mutation.isPending && (
        <ErrorState
          message={(mutation.error as Error).message}
          onRetry={handleSubmit}
        />
      )}

      {!mutation.isPending && !mutation.isError && !result && (
        <EmptyState
          title="输入英文内容开始学习"
          hint="支持单词、短语和句子，结果会包含音标、释义、例句与难点单词。"
          icon="📖"
        />
      )}

      {result && (
        <div className="space-y-3">
          <div className="flex items-center gap-2 text-sm text-text-muted">
            <span>
              类型：
              <span className="ml-1 font-medium text-text">
                {result.input_type === 'word'
                  ? '单词'
                  : result.input_type === 'phrase'
                    ? '短语'
                    : '句子'}
              </span>
            </span>
            {result.cached && (
              <span className="rounded-full bg-surface-2 px-2 py-0.5 text-xs">
                复用历史结果
              </span>
            )}
          </div>

          {result.result.word && <WordResultView data={result.result.word} />}
          {result.result.phrase_sentence && (
            <PhraseSentenceView
              data={result.result.phrase_sentence}
              onWordClick={setDrawerWord}
            />
          )}
        </div>
      )}

      {/* 难点单词详情抽屉 */}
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
