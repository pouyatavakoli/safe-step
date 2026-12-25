"use client";

import { useId, type ReactNode } from "react";

type Props<V> = {
  legend: ReactNode;
  hint?: ReactNode;
  options: readonly { value: V; label: ReactNode }[];
  value: V | null;
  onChange: (value: V) => void;
};

/** A question with one answer, shown as a row of buttons. */
export function Choice<V extends string | number>({ legend, hint, options, value, onChange }: Props<V>) {
  const name = useId();
  return (
    <fieldset aria-describedby={hint ? `${name}-hint` : undefined}>
      <legend className="text-[15px] font-semibold">{legend}</legend>
      {hint && (
        <p id={`${name}-hint`} className="text-sm text-muted">
          {hint}
        </p>
      )}
      <div className="mt-1.5 flex flex-wrap gap-1.5">
        {options.map((option) => (
          <label key={option.value} className="relative flex-1">
            <input type="radio" name={name} checked={value === option.value} onChange={() => onChange(option.value)} className="peer absolute inset-0 cursor-pointer opacity-0" />
            <span className="grid min-h-11 place-items-center rounded-lg border border-field px-2 py-1 text-center text-[15px] font-semibold peer-checked:border-teal peer-checked:bg-teal peer-checked:text-white peer-hover:bg-wash peer-checked:peer-hover:bg-teal peer-focus-visible:outline-3 peer-focus-visible:outline-offset-2 peer-focus-visible:outline-sun">
              {option.label}
            </span>
          </label>
        ))}
      </div>
    </fieldset>
  );
}
