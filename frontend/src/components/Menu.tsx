"use client";

import { useEffect, useRef, useState, type ReactNode } from "react";

type Props = { label: string; button: ReactNode; buttonClass?: string; className?: string; /** The side of the button that the list lines up with. */ align?: "start" | "end"; children: ReactNode };

/** A button that opens a list of links. Escape, a click outside, or choosing an item closes it. */
export function Menu({ label, button, buttonClass = "", className = "", align = "end", children }: Props) {
  const [open, setOpen] = useState(false);
  const box = useRef<HTMLDivElement>(null);
  const trigger = useRef<HTMLButtonElement>(null);

  useEffect(() => {
    if (!open) return;
    const outside = (event: PointerEvent) => {
      if (!box.current?.contains(event.target as Node)) setOpen(false);
    };
    const escape = (event: KeyboardEvent) => {
      if (event.key !== "Escape") return;
      setOpen(false);
      trigger.current?.focus();
    };
    document.addEventListener("pointerdown", outside);
    document.addEventListener("keydown", escape);
    return () => {
      document.removeEventListener("pointerdown", outside);
      document.removeEventListener("keydown", escape);
    };
  }, [open]);

  return (
    <div ref={box} className={`relative ${className}`}>
      <button
        ref={trigger}
        type="button"
        aria-label={label}
        aria-expanded={open}
        onClick={() => setOpen(!open)}
        className={buttonClass || "grid size-11 place-items-center rounded-lg hover:bg-wash"}
      >
        {button}
      </button>
      {open && (
        <div
          onClick={() => setOpen(false)}
          className={`absolute ${align === "end" ? "end-0" : "start-0"} top-full z-40 mt-2 grid min-w-56 rounded-xl border border-line bg-paper p-1.5 shadow-lg`}
        >
          {children}
        </div>
      )}
    </div>
  );
}

export const menuItem = "flex min-h-11 w-full items-center gap-3 rounded-lg px-3 text-start hover:bg-wash";
