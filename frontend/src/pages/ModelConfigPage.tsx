// 模型配置页：新增/编辑/删除/设为默认/测试。
import { useEffect, useState } from 'react';
import {
  useMutation,
  useQuery,
  useQueryClient,
} from '@tanstack/react-query';
import {
  createConfig,
  deleteConfig,
  listConfigs,
  setDefaultConfig,
  testConfig,
  updateConfig,
} from '../api/client';
import type { ModelConfig, ModelConfigInput, Provider, TestResult } from '../api/types';
import { Badge, Button, Card, EmptyState, ErrorState, Loading, Spinner } from '../components/ui';

const emptyInput: ModelConfigInput = {
  name: '',
  provider: 'openai_compatible',
  base_url: '',
  model: '',
  api_key: '',
  is_default: false,
};

export function ModelConfigPage() {
  const queryClient = useQueryClient();
  const { data: configs, isLoading, error } = useQuery({
    queryKey: ['model-configs'],
    queryFn: listConfigs,
  });

  const invalidate = () => queryClient.invalidateQueries({ queryKey: ['model-configs'] });

  const [editing, setEditing] = useState<ModelConfig | null>(null);
  const [showForm, setShowForm] = useState(false);

  const createMut = useMutation({ mutationFn: createConfig, onSuccess: invalidate });
  const updateMut = useMutation({ mutationFn: (v: { id: number; input: ModelConfigInput }) => updateConfig(v.id, v.input), onSuccess: invalidate });
  const deleteMut = useMutation({ mutationFn: deleteConfig, onSuccess: invalidate });
  const setDefaultMut = useMutation({ mutationFn: setDefaultConfig, onSuccess: invalidate });

  const openCreate = () => {
    setEditing(null);
    setShowForm(true);
  };
  const openEdit = (c: ModelConfig) => {
    setEditing(c);
    setShowForm(true);
  };

  return (
    <div className="space-y-5">
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-xl font-semibold">模型配置</h1>
          <p className="mt-1 text-sm text-text-muted">
            管理 OpenAI-compatible 与 Anthropic 模型配置。点击「启用」选择当前学习使用的模型，同一时间只有一个启用。
          </p>
        </div>
        <Button onClick={openCreate}>+ 新增配置</Button>
      </div>

      {isLoading && <Loading />}
      {error && (
        <ErrorState message={(error as Error).message} onRetry={() => queryClient.refetchQueries({ queryKey: ['model-configs'] })} />
      )}

      {!isLoading && !error && (
        <>
          {(!configs || configs.length === 0) && !showForm && (
            <EmptyState
              title="还没有模型配置"
              hint="点击右上角「新增配置」添加你的第一个模型。"
              icon="⚙️"
            />
          )}

          <div className="grid gap-4 md:grid-cols-2">
            {configs?.map((c) => (
              <ConfigCard
                key={c.id}
                config={c}
                onEdit={() => openEdit(c)}
                onDelete={() => {
                  if (confirm(`确定删除配置「${c.name}」？`)) deleteMut.mutate(c.id);
                }}
                onSetDefault={() => setDefaultMut.mutate(c.id)}
              />
            ))}
          </div>
        </>
      )}

      {showForm && (
        <ConfigForm
          initial={editing}
          onCancel={() => setShowForm(false)}
          onSubmit={(input) => {
            if (editing) {
              updateMut.mutate(
                { id: editing.id, input },
                { onSuccess: () => setShowForm(false) },
              );
            } else {
              createMut.mutate(input, { onSuccess: () => setShowForm(false) });
            }
          }}
          submitting={createMut.isPending || updateMut.isPending}
          submitError={
            (createMut.error as Error)?.message ||
            (updateMut.error as Error)?.message
          }
        />
      )}
    </div>
  );
}

function ConfigCard({
  config,
  onEdit,
  onDelete,
  onSetDefault,
}: {
  config: ModelConfig;
  onEdit: () => void;
  onDelete: () => void;
  onSetDefault: () => void;
}) {
  const [testing, setTesting] = useState(false);
  const [testResult, setTestResult] = useState<TestResult | null>(null);

  const handleTest = async () => {
    setTesting(true);
    setTestResult(null);
    try {
      const r = await testConfig(config.id);
      setTestResult(r);
    } catch (e) {
      setTestResult({ ok: false, message: (e as Error).message });
    } finally {
      setTesting(false);
    }
  };

  return (
    <Card className="p-5">
      <div className="flex items-start justify-between">
        <div>
          <div className="flex items-center gap-2">
            <h3 className="font-semibold text-text">{config.name}</h3>
            {config.is_default && <Badge color="success">● 已启用</Badge>}
          </div>
          <p className="mt-1 text-sm text-text-muted">
            {config.provider === 'openai_compatible' ? 'OpenAI 兼容' : 'Anthropic'} ·{' '}
            {config.model}
          </p>
          <p className="mt-0.5 break-all text-xs text-text-muted">{config.base_url}</p>
          <p className="mt-0.5 text-xs text-text-muted">
            API Key：{config.api_key_masked || '未设置'}
          </p>
        </div>
      </div>

      {testResult && (
        <div
          className={`mt-3 rounded-md border px-3 py-2 text-sm ${
            testResult.ok
              ? 'border-success/30 bg-success/5 text-success'
              : 'border-danger/30 bg-danger/5 text-danger'
          }`}
        >
          {testResult.ok ? '✅' : '❌'} {testResult.message}
        </div>
      )}

      <div className="mt-4 flex flex-wrap gap-2">
        <Button variant="secondary" onClick={handleTest} disabled={testing}>
          {testing && <Spinner className="h-4 w-4" />}
          {testing ? '测试中…' : '测试配置'}
        </Button>
        <Button variant="secondary" onClick={onEdit}>编辑</Button>
        {config.is_default ? (
          <Button variant="secondary" disabled>✓ 已启用</Button>
        ) : (
          <Button onClick={onSetDefault}>启用</Button>
        )}
        <Button variant="danger" onClick={onDelete}>删除</Button>
      </div>
    </Card>
  );
}

function ConfigForm({
  initial,
  onSubmit,
  onCancel,
  submitting,
  submitError,
}: {
  initial: ModelConfig | null;
  onSubmit: (input: ModelConfigInput) => void;
  onCancel: () => void;
  submitting: boolean;
  submitError?: string;
}) {
  const [form, setForm] = useState<ModelConfigInput>({
    ...emptyInput,
    is_default: initial?.is_default ?? false,
  });
  const [showKey, setShowKey] = useState(false);

  // 编辑模式预填。
  useEffect(() => {
    if (initial) {
      setForm({
        name: initial.name,
        provider: initial.provider,
        base_url: initial.base_url,
        model: initial.model,
        api_key: '', // 编辑时不回填明文，留空表示不改。
        is_default: initial.is_default,
      });
    }
  }, [initial]);

  const set = <K extends keyof ModelConfigInput>(k: K, v: ModelConfigInput[K]) =>
    setForm((f) => ({ ...f, [k]: v }));

  const valid =
    form.name.trim() && form.base_url.trim() && form.model.trim() && (initial ? true : form.api_key.trim());

  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/40 p-4">
      <Card className="w-full max-w-lg p-6">
        <h2 className="mb-4 text-lg font-semibold">
          {initial ? '编辑配置' : '新增配置'}
        </h2>

        <div className="space-y-4">
          <Field label="配置名称">
            <input
              value={form.name}
              onChange={(e) => set('name', e.target.value)}
              placeholder="例如：本地 GLM"
              className={inputCls}
            />
          </Field>

          <Field label="Provider">
            <select
              value={form.provider}
              onChange={(e) => set('provider', e.target.value as Provider)}
              className={inputCls}
            >
              <option value="openai_compatible">openai_compatible（/v1/chat/completions）</option>
              <option value="anthropic">anthropic（/v1/messages）</option>
            </select>
          </Field>

          <Field label="Base URL">
            <input
              value={form.base_url}
              onChange={(e) => set('base_url', e.target.value)}
              placeholder="例如：https://open.bigmodel.cn/api/paas/v4"
              className={inputCls}
            />
          </Field>

          <Field label="Model">
            <input
              value={form.model}
              onChange={(e) => set('model', e.target.value)}
              placeholder="例如：glm-4-flash"
              className={inputCls}
            />
          </Field>

          <Field
            label={
              initial
                ? 'API Key（留空表示不修改）'
                : 'API Key'
            }
          >
            <div className="flex gap-2">
              <input
                type={showKey ? 'text' : 'password'}
                value={form.api_key}
                onChange={(e) => set('api_key', e.target.value)}
                placeholder={initial ? '••••••（保留原 Key 请留空）' : '输入 API Key'}
                className={inputCls}
                autoComplete="off"
              />
              <Button variant="secondary" onClick={() => setShowKey((s) => !s)}>
                {showKey ? '隐藏' : '显示'}
              </Button>
            </div>
          </Field>

          <label className="flex items-center gap-2 text-sm text-text">
            <input
              type="checkbox"
              checked={form.is_default}
              onChange={(e) => set('is_default', e.target.checked)}
              className="h-4 w-4"
            />
            启用此模型（作为学习使用的模型）
          </label>
        </div>

        {submitError && (
          <p className="mt-3 text-sm text-danger">{submitError}</p>
        )}

        <div className="mt-6 flex justify-end gap-2">
          <Button variant="ghost" onClick={onCancel}>取消</Button>
          <Button onClick={() => valid && onSubmit(form)} disabled={!valid || submitting}>
            {submitting && <Spinner className="h-4 w-4" />}
            {submitting ? '保存中…' : '保存'}
          </Button>
        </div>
      </Card>
    </div>
  );
}

const inputCls =
  'w-full rounded-md border border-border bg-bg px-3 py-2 text-sm text-text outline-none focus:border-primary';

function Field({ label, children }: { label: string; children: React.ReactNode }) {
  return (
    <div>
      <label className="mb-1 block text-sm font-medium text-text">{label}</label>
      {children}
    </div>
  );
}
