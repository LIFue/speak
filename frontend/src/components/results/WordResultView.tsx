// 单词结构化结果展示。
import type { WordResult } from '../../api/types';
import { Badge, Card, SectionTitle } from '../ui';

export function WordResultView({ data }: { data: WordResult }) {
  return (
    <div className="space-y-4">
      {/* 头部：原词 + 音标 */}
      <Card className="p-5">
        <div className="flex flex-wrap items-baseline gap-x-4 gap-y-1">
          <h2 className="text-2xl font-semibold text-text">{data.word}</h2>
          {data.phonetics?.map((p, i) => (
            <span key={i} className="text-text-muted">
              {p.notation && <span className="mr-1 text-xs">{p.notation}</span>}
              {p.value}
            </span>
          ))}
        </div>
      </Card>

      <div className="grid gap-4 md:grid-cols-2">
        {/* 释义 */}
        {data.parts_of_speech?.length > 0 && (
          <Card className="p-5">
            <SectionTitle icon="📝">释义</SectionTitle>
            <ul className="space-y-3">
              {data.parts_of_speech.map((pos, i) => (
                <li key={i}>
                  <div className="mb-1">
                    <Badge color="primary">{pos.pos}</Badge>
                  </div>
                  <ol className="ml-4 list-decimal space-y-1 text-sm text-text">
                    {pos.definitions.map((d, j) => (
                      <li key={j}>{d}</li>
                    ))}
                  </ol>
                </li>
              ))}
            </ul>
          </Card>
        )}

        {/* 常见搭配 */}
        {data.collocations?.length > 0 && (
          <Card className="p-5">
            <SectionTitle icon="🔗">常见搭配</SectionTitle>
            <ul className="space-y-2 text-sm">
              {data.collocations.map((c, i) => (
                <li key={i} className="flex gap-2">
                  <span className="font-medium text-text">{c.phrase}</span>
                  <span className="text-text-muted">{c.meaning_cn}</span>
                </li>
              ))}
            </ul>
          </Card>
        )}

        {/* 近义 / 反义 */}
        {(data.synonyms?.length > 0 || data.antonyms?.length > 0) && (
          <Card className="p-5">
            <SectionTitle icon="🔁">近义 / 反义</SectionTitle>
            <div className="space-y-2 text-sm">
              {data.synonyms?.length > 0 && (
                <div>
                  <span className="text-text-muted">近义：</span>
                  <span className="text-text">{data.synonyms.join('、')}</span>
                </div>
              )}
              {data.antonyms?.length > 0 && (
                <div>
                  <span className="text-text-muted">反义：</span>
                  <span className="text-text">{data.antonyms.join('、')}</span>
                </div>
              )}
            </div>
          </Card>
        )}

        {/* 易混点 */}
        {data.confusables?.length > 0 && (
          <Card className="p-5">
            <SectionTitle icon="⚠️">易混点</SectionTitle>
            <ul className="space-y-1 text-sm text-text">
              {data.confusables.map((c, i) => (
                <li key={i}>· {c}</li>
              ))}
            </ul>
          </Card>
        )}
      </div>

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
