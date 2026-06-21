// 通用 UI 组件：加载、错误、空状态、徽章、按钮。
import type { ReactNode } from 'react';

/** 加载中。 */
export function Loading({ label = '加载中…' }: { label?: string }) {
  return (
    <div className="flex items-center justify-center gap-3 py-10 text-text-muted">
      <Spinner />
      <span>{label}</span>
    </div>
  );
}

/** 旋转图标。 */
export function Spinner({ className = '' }: { className?: string }) {
  return (
    <svg
      className={`animate-spin h-5 w-5 ${className}`}
      viewBox="0 0 24 24"
      fill="none"
      aria-hidden="true"
    >
      <circle
        className="opacity-25"
        cx="12"
        cy="12"
        r="10"
        stroke="currentColor"
        strokeWidth="4"
      />
      <path
        className="opacity-75"
        fill="currentColor"
        d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4z"
      />
    </svg>
  );
}

/** 错误状态。 */
export function ErrorState({
  message,
  onRetry,
}: {
  message: string;
  onRetry?: () => void;
}) {
  return (
    <div className="rounded-lg border border-danger/30 bg-danger/5 px-4 py-3 text-sm text-danger">
      <div className="flex items-start gap-2">
        <span className="mt-0.5">⚠️</span>
        <div className="flex-1">
          <p>{message}</p>
          {onRetry && (
            <button
              onClick={onRetry}
              className="mt-2 rounded border border-danger/40 px-2 py-0.5 text-xs hover:bg-danger/10"
            >
              重试
            </button>
          )}
        </div>
      </div>
    </div>
  );
}

/** 空状态。 */
export function EmptyState({
  title,
  hint,
  icon = '📭',
}: {
  title: string;
  hint?: string;
  icon?: string;
}) {
  return (
    <div className="flex flex-col items-center justify-center gap-2 py-12 text-center">
      <span className="text-3xl">{icon}</span>
      <p className="text-text font-medium">{title}</p>
      {hint && <p className="text-sm text-text-muted">{hint}</p>}
    </div>
  );
}

/** 徽章。 */
export function Badge({
  children,
  color = 'neutral',
}: {
  children: ReactNode;
  color?: 'neutral' | 'primary' | 'success' | 'warning' | 'accent';
}) {
  const colors: Record<string, string> = {
    neutral: 'bg-surface-2 text-text-muted border-border',
    primary: 'bg-primary/10 text-primary border-primary/30',
    success: 'bg-success/10 text-success border-success/30',
    warning: 'bg-warning/10 text-warning border-warning/30',
    accent: 'bg-accent/10 text-accent border-accent/30',
  };
  return (
    <span
      className={`inline-flex items-center rounded-full border px-2 py-0.5 text-xs ${colors[color]}`}
    >
      {children}
    </span>
  );
}

/** 主按钮。 */
export function Button({
  children,
  onClick,
  type = 'button',
  variant = 'primary',
  disabled,
  className = '',
}: {
  children: ReactNode;
  onClick?: () => void;
  type?: 'button' | 'submit';
  variant?: 'primary' | 'secondary' | 'ghost' | 'danger';
  disabled?: boolean;
  className?: string;
}) {
  const variants: Record<string, string> = {
    primary:
      'bg-primary text-white hover:bg-primary-hover disabled:opacity-50',
    secondary:
      'bg-surface-2 text-text border border-border hover:border-primary/40',
    ghost: 'text-text-muted hover:text-text hover:bg-surface-2',
    danger: 'bg-danger text-white hover:opacity-90',
  };
  return (
    <button
      type={type}
      onClick={onClick}
      disabled={disabled}
      className={`inline-flex items-center justify-center gap-1.5 rounded-md px-4 py-2 text-sm font-medium transition-colors ${variants[variant]} ${className}`}
    >
      {children}
    </button>
  );
}

/** 卡片容器。 */
export function Card({
  children,
  className = '',
}: {
  children: ReactNode;
  className?: string;
}) {
  return (
    <div
      className={`rounded-xl border border-border bg-surface ${className}`}
    >
      {children}
    </div>
  );
}

/** 区块标题。 */
export function SectionTitle({
  children,
  icon,
}: {
  children: ReactNode;
  icon?: string;
}) {
  return (
    <h3 className="mb-3 flex items-center gap-2 text-sm font-semibold text-text-muted">
      {icon && <span>{icon}</span>}
      {children}
    </h3>
  );
}
