import type { ReactNode } from "react";

type Props = { label: ReactNode; /** Says which thing it switches, when the label alone does not. */ name?: string; checked: boolean; disabled?: boolean; onChange: (on: boolean) => void };

/** Turns one thing on or off at once. */
export function Switch({ label, name, checked, disabled, onChange }: Props) {
  return (
    <label className="relative inline-flex min-h-11 items-center gap-2.5 text-[15px]">
      <input
        type="checkbox"
        role="switch"
        aria-label={name}
        checked={checked}
        disabled={disabled}
        onChange={(event) => onChange(event.target.checked)}
        className="peer absolute inset-0 cursor-pointer opacity-0 disabled:cursor-not-allowed"
      />
      <span
        aria-hidden="true"
        className="relative h-6 w-10 shrink-0 rounded-full bg-field transition-colors after:absolute after:start-0.5 after:top-0.5 after:size-5 after:rounded-full after:bg-paper after:transition-transform peer-checked:bg-teal peer-checked:after:translate-x-4 peer-focus-visible:outline-3 peer-focus-visible:outline-offset-2 peer-focus-visible:outline-sun peer-disabled:opacity-60 rtl:peer-checked:after:-translate-x-4"
      />
      {label}
    </label>
  );
}
