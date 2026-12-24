"use client";

import { useId, type ComponentProps, type ReactNode } from "react";

export const inputClass =
  "w-full min-h-11 rounded-lg border border-field bg-paper px-3 py-2 text-base font-normal text-ink aria-[invalid=true]:border-accent";

type Shared = { label: ReactNode; hint?: ReactNode; error?: ReactNode };

function Frame({ id, label, hint, error, children }: Shared & { id: string; children: ReactNode }) {
  return (
    <div className="flex flex-col gap-1.5">
      <label htmlFor={id} className="text-[15px] font-semibold">
        {label}
      </label>
      {children}
      {hint && (
        <p id={`${id}-hint`} className="text-sm text-muted">
          {hint}
        </p>
      )}
      {error && (
        <p id={`${id}-error`} className="text-sm font-semibold text-accent">
          {error}
        </p>
      )}
    </div>
  );
}

const describe = (id: string, { hint, error }: Shared) => ({
  "aria-invalid": Boolean(error),
  "aria-describedby": [hint && `${id}-hint`, error && `${id}-error`].filter(Boolean).join(" ") || undefined,
});

export function TextField({ label, hint, error, className = "", ...rest }: ComponentProps<"input"> & Shared) {
  const id = useId();
  const shared = { label, hint, error };
  return (
    <Frame id={id} {...shared}>
      <input id={id} className={`${inputClass} ${className}`} {...describe(id, shared)} {...rest} />
    </Frame>
  );
}

export function TextArea({ label, hint, error, className = "", ...rest }: ComponentProps<"textarea"> & Shared) {
  const id = useId();
  const shared = { label, hint, error };
  return (
    <Frame id={id} {...shared}>
      <textarea id={id} rows={4} className={`${inputClass} ${className}`} {...describe(id, shared)} {...rest} />
    </Frame>
  );
}

export function SelectField({ label, hint, error, className = "", ...rest }: ComponentProps<"select"> & Shared) {
  const id = useId();
  const shared = { label, hint, error };
  return (
    <Frame id={id} {...shared}>
      <select id={id} className={`${inputClass} ${className}`} {...describe(id, shared)} {...rest} />
    </Frame>
  );
}
