"use client";

import { useId, useRef, type KeyboardEvent, type ReactNode } from "react";

type Props<K extends string> = { label: string; tabs: Record<K, ReactNode>; value: K; onChange: (key: K) => void; children: ReactNode; className?: string };

export function Tabs<K extends string>({ label, tabs, value, onChange, children, className = "" }: Props<K>) {
  const id = useId();
  const list = useRef<HTMLDivElement>(null);
  const keys = Object.keys(tabs) as K[];

  function move(event: KeyboardEvent) {
    const forward = getComputedStyle(event.currentTarget).direction === "rtl" ? "ArrowLeft" : "ArrowRight";
    if (event.key !== "ArrowLeft" && event.key !== "ArrowRight") return;
    event.preventDefault();
    const index = (keys.indexOf(value) + (event.key === forward ? 1 : -1) + keys.length) % keys.length;
    onChange(keys[index]!);
    (list.current?.children[index] as HTMLElement | undefined)?.focus();
  }

  return (
    <>
      <div ref={list} role="tablist" aria-label={label} onKeyDown={move} className={`flex gap-1 overflow-x-auto border-b border-line ${className}`}>
        {keys.map((key) => (
          <button
            key={key}
            type="button"
            role="tab"
            id={`${id}-${key}`}
            aria-selected={key === value}
            aria-controls={`${id}-panel`}
            tabIndex={key === value ? 0 : -1}
            onClick={() => onChange(key)}
            className="min-h-11 whitespace-nowrap border-b-[3px] border-transparent px-3.5 text-[15px] font-semibold text-muted -outline-offset-2 aria-selected:border-accent aria-selected:text-ink"
          >
            {tabs[key]}
          </button>
        ))}
      </div>
      <div role="tabpanel" id={`${id}-panel`} aria-labelledby={`${id}-${value}`}>
        {children}
      </div>
    </>
  );
}
