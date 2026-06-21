// 短语/句子结构化结果展示。难点单词可点击。
import type { PhraseSentenceResult } from '../../api/types';
import { Badge, Card, SectionTitle } from '../ui';

export function PhraseSentenceView({
  data,
  onWordClick,
}: {
  data: PhraseSentenceResult;
  onWordClick?: (word: string) => void;
}) {
  return (
    <div className="space-y-4">
      {/* 整体翻译 */}
      <Card className="p-5">
        <SectionTitle icon="🌐">整体翻译</SectionTitle>
        <p className="text-lg text-text">{data.translation}</p>
        {data.natural_forms?.length > 0 && (
          <div className="mt-3 flex flex-wrap gap-2">
            {data.natural_forms.map((f, i) => (
              <Badge key={i} color="accent">
                {f}
              </Badge>
            ))}
          </div>
        )}
      </Card>

      <div className="grid gap-4 md:grid-cols-2">
        {/* 语义解释 */}
        {data.explanation && (
          <Card className="p-5">
            <SectionTitle icon="💡">语义解释</SectionTitle>
            <p className="whitespace-pre-line text-sm text-text">{data.explanation}</p>
          </Card>
        )}

        {/* 语法/用法难点 */}
        {data.grammar_notes?.length > 0 && (
          <Card className="p-5">
            <SectionTitle icon="📐">语法 / 用法难点</SectionTitle>
            <ul className="space-y-1 text-sm text-text">
              {data.grammar_notes.map((n, i) => (
                <li key={i}>· {n}</li>
              ))}
            </ul>
          </Card>
        )}
      </div>

      {/* 难点单词（可点击） */}
      {data.key_vocabulary?.length > 0 && (
        <Card className="p-5">
          <SectionTitle icon="🔑">难点单词（点击查看详情）</SectionTitle>
          <div className="flex flex-wrap gap-2">
            {data.key_vocabulary.map((v, i) => (
              <button
                key={i}
                onClick={() => onWordClick?.(v.word)}
                className="group rounded-lg border border-border bg-surface-2 px-3 py-1.5 text-left transition-colors hover:border-primary/50 hover:bg-primary/5"
                title={`点击查询「${v.word}」`}
              >
                <span className="font-medium text-primary group-hover:underline">
                  {v.word}
                </span>
                <span className="ml-2 text-xs text-text-muted">{v.meaning_cn}</span>
              </button>
            ))}
          </div>
        </Card>
      )}

      {/* 例句 */}
      {data.examples?.length > 0 && (
        <Card className="p-5">
          <SectionTitle icon="💬">例句</SectionTitle>
          <ul className="space-y-3">
            {data.examples.map((ex, i) => (
              <li key={i} className="border-l-2 border-primary/40 pl-3">
                <p className="text-text">{ex.english}</p>
                <p className="text-sm text-text-muted">{ex.translation}</p>
              </li>
            ))}
          </ul>
        </Card>
      )}
    </div>
  );
}
