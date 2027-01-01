"use client";

import { StarIcon as EmptyStar, XMarkIcon } from "@heroicons/react/24/outline";
import { StarIcon } from "@heroicons/react/24/solid";
import { useId, useRef } from "react";
import { useFormat, useMessages } from "@/lib/i18n/client";
import { reviewMessages } from "./messages";

/** One to five stars for one aspect, or none. */
export function StarPicker({ name, value, onChange }: { name: string; value: number | null; onChange: (stars: number | null) => void }) {
  const t = useMessages(reviewMessages);
  const format = useFormat();
  const id = useId();
  const first = useRef<HTMLInputElement>(null);
  return (
    <div role="radiogroup" aria-labelledby={id} className="grid grid-cols-[minmax(0,1fr)_44px] items-center gap-x-2 border-t border-line py-1.5 sm:grid-cols-[minmax(0,1fr)_auto_44px]">
      <span id={id} dir="auto" className="text-[15px] font-semibold leading-snug">
        {name}
      </span>
      <span className="flex max-sm:order-last max-sm:col-span-2">
        {[1, 2, 3, 4, 5].map((stars) => {
          const filled = value !== null && stars <= value;
          const Star = filled ? StarIcon : EmptyStar;
          return (
            <label key={stars} className="relative grid h-11 min-w-11 flex-1 place-items-center">
              <input
                ref={stars === 1 ? first : undefined}
                type="radio"
                name={id}
                aria-label={t.outOf(format.number(stars))}
                checked={value === stars}
                onChange={() => onChange(stars)}
                className="peer absolute inset-0 cursor-pointer opacity-0"
              />
              <span className="grid size-11 place-items-center rounded-lg peer-hover:bg-wash peer-focus-visible:outline-3 peer-focus-visible:-outline-offset-2 peer-focus-visible:outline-sun">
                <Star strokeWidth={filled ? 1 : 1.25} className={`col-start-1 row-start-1 size-9 ${filled ? "stroke-warn text-sun" : "text-field"}`} />
                <span aria-hidden="true" className={`col-start-1 row-start-1 pt-1 text-[13px] font-bold leading-none ${filled ? "text-ink" : "text-muted"}`}>
                  {format.number(stars)}
                </span>
              </span>
            </label>
          );
        })}
      </span>
      <button
        type="button"
        aria-label={t.clear(name)}
        title={t.clear(name)}
        onClick={() => {
          // This button goes away with the stars, so the focus moves to them.
          first.current?.focus();
          onChange(null);
        }}
        className={`grid size-11 place-items-center rounded-lg text-muted hover:bg-wash hover:text-ink ${value === null ? "invisible" : ""}`}
      >
        <XMarkIcon className="size-5" />
      </button>
    </div>
  );
}
