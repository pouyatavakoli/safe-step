import type { ReactNode } from "react";

export function StatList({ items }: { items: [label: string, value: ReactNode][] }) {
  return (
    <dl className="flex flex-wrap gap-x-9 gap-y-4">
      {items.map(([label, value]) => (
        <div key={label} className="flex flex-col-reverse">
          <dt className="text-sm text-muted">{label}</dt>
          <dd className="text-2xl font-bold leading-tight">{value}</dd>
        </div>
      ))}
    </dl>
  );
}

export function Progress({ label, value, max }: { label: string; value: number; max: number }) {
  const part = max ? Math.max(0, Math.min(1, value / max)) : 0;
  return (
    <div role="progressbar" aria-label={label} aria-valuemin={0} aria-valuemax={max} aria-valuenow={Math.max(0, Math.min(max, value))} className="h-2 overflow-hidden rounded bg-line">
      <div className="h-full bg-teal" style={{ width: `${part * 100}%` }} />
    </div>
  );
}
