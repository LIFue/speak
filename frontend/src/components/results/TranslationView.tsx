// 中转英多表达结果展示，突出推荐表达。
import type { TranslationResult } from '../../api/types';
import { Badge, Card, SectionTitle } from '../ui';

const formalityColor: Record<string, 'success' | 'accent' | 'warning' | 'neutral'> = {
  casual: 'success',
  neutral: 'accent',
  formal: 'warning',
};

export function TranslationView({ data }: { data: TranslationResult }) {
  return (
    <div className="space-y-4">
      {/* 推荐表达 */}
      <Card className="border-primary/40 bg-primary/5 p-5">
        <div className="mb-2 flex items-center gap-2">
          <Badge color="primary">⭐ 推荐</Badge>
        </div>
        <p className="text-xl font-semibold text-text">{data.recommendation}</p>
        {data.reason && (
          <p className="mt-2 text-sm text-text-muted">推荐理由：{data.reason}</p>
        )}
      </Card>

      {/* 全部表达 */}
      <SectionTitle icon="📋">全部表达（共 {data.expressions.length} 种）</SectionTitle>
      <div className="grid gap-4 md:grid-cols-2">
        {data.expressions.map((ex, i) => {
          const isRec = ex.english === data.recommendation;
          return (
            <Card
              key={i}
              className={`p-5 ${isRec ? 'ring-1 ring-primary/40' : ''}`}
            >
              <div className="mb-2 flex flex-wrap items-center gap-2">
                {isRec && <Badge color="primary">推荐</Badge>}
                {ex.formality && (
                  <Badge color={formalityColor[ex.formality] ?? 'neutral'}>
                    {ex.formality}
                  </Badge>
                )}
              </div>
              <p className="text-lg font-medium text-text">{ex.english}</p>
              <p className="mt-1 text-sm text-text-muted">{ex.meaning_cn}</p>

              <dl className="mt-3 space-y-1.5 text-sm">
                {ex.scenario && (
                  <div>
                    <dt className="inline text-text-muted">适用场景：</dt>
                    <dd className="ml-1 inline text-text">{ex.scenario}</dd>
                  </div>
                )}
                {ex.naturalness && (
                  <div>
                    <dt className="inline text-text-muted">自然度：</dt>
                    <dd className="ml-1 inline text-text">{ex.naturalness}</dd>
                  </div>
                )}
                {ex.difference && (
                  <div>
                    <dt className="inline text-text-muted">区别：</dt>
                    <dd className="ml-1 inline text-text">{ex.difference}</dd>
                  </div>
                )}
                {ex.example && (
                  <div className="border-t border-border pt-1.5 text-text-muted">
                    例：{ex.example}
                  </div>
                )}
              </dl>
            </Card>
          );
        })}
      </div>
    </div>
  );
}
