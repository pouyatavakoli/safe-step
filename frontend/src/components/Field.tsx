"use client";

import { ChevronDownIcon } from "@heroicons/react/24/outline";
import { useId, useRef, type ChangeEvent, type ComponentProps, type ReactNode } from "react";
import { useEarlyText } from "./useEarlyText";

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

type TextProps<T extends "input" | "textarea"> = Omit<ComponentProps<T>, "ref"> & Shared;
/** The event that React would have sent for text it did not see. */
const asChange = <T,>(field: T) => ({ target: field, currentTarget: field }) as ChangeEvent<T>;

export function TextField({ label, hint, error, className = "", ...rest }: TextProps<"input">) {
  const id = useId();
  const field = useRef<HTMLInputElement>(null);
  const shared = { label, hint, error };
  useEarlyText(field, rest.value, (element) => rest.onChange?.(asChange(element)));
  return (
    <Frame id={id} {...shared}>
      <input ref={field} id={id} spellCheck={rest.type === "email" || rest.type === "url" ? false : undefined} className={`${inputClass} ${className}`} {...describe(id, shared)} {...rest} />
    </Frame>
  );
}

export function TextArea({ label, hint, error, className = "", ...rest }: TextProps<"textarea">) {
  const id = useId();
  const field = useRef<HTMLTextAreaElement>(null);
  const shared = { label, hint, error };
  useEarlyText(field, rest.value, (element) => rest.onChange?.(asChange(element)));
  return (
    <Frame id={id} {...shared}>
      <textarea ref={field} id={id} rows={4} className={`${inputClass} ${className}`} {...describe(id, shared)} {...rest} />
    </Frame>
  );
}

/** A list to choose from, with one arrow for every browser. `className` is for the box around it. */
export function Select({ className = "", ...rest }: ComponentProps<"select">) {
  return (
    <span className={`relative block ${className}`}>
      <select className={`${inputClass} cursor-pointer appearance-none truncate !pe-10`} {...rest} />
      <ChevronDownIcon className="pointer-events-none absolute end-3 top-1/2 size-4 -translate-y-1/2 text-muted" />
    </span>
  );
}

export function SelectField({ label, hint, error, className, ...rest }: ComponentProps<"select"> & Shared) {
  const id = useId();
  const shared = { label, hint, error };
  return (
    <Frame id={id} {...shared}>
      <Select id={id} className={className} {...describe(id, shared)} {...rest} />
    </Frame>
  );
}
