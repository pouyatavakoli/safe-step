"use client";

import { MagnifyingGlassIcon, XMarkIcon } from "@heroicons/react/24/outline";
import { useRef, type ComponentProps, type RefObject } from "react";
import { useMessages } from "@/lib/i18n/client";
import { markParts } from "@/lib/text";
import { inputClass } from "./Field";
import { shared } from "./messages";
import { useEarlyText } from "./useEarlyText";

type Props = Omit<ComponentProps<"input">, "value" | "onChange" | "type"> & { /** Read aloud, and shown in the empty field when there is no shorter `placeholder`. */ label: string; value: string; onChange: (value: string) => void; inputRef?: RefObject<HTMLInputElement | null> };

/** The one search field of the whole site. Escape and the button empty it. */
export function SearchField({ label, value, onChange, className = "", inputRef, onKeyDown, ...rest }: Props) {
  const t = useMessages(shared);
  const box = useRef<HTMLDivElement>(null);
  const field = useRef<HTMLInputElement>(null);
  useEarlyText(field, value, (element) => onChange(element.value));
  return (
    <div ref={box} className={`relative min-w-0 ${className}`}>
      <MagnifyingGlassIcon className="pointer-events-none absolute start-3 top-3 size-5 text-muted" />
      <input
        ref={(element) => {
          field.current = element;
          if (inputRef) inputRef.current = element;
        }}
        type="search"
        aria-label={label}
        placeholder={label}
        autoComplete="off"
        enterKeyHint="search"
        value={value}
        onChange={(event) => onChange(event.target.value)}
        onKeyDown={(event) => {
          onKeyDown?.(event);
          if (event.key === "Escape" && value && !event.defaultPrevented) {
            // A panel or a dialog around the field stays open.
            event.stopPropagation();
            onChange("");
          }
        }}
        className={`${inputClass} text-ellipsis ps-10 ${value ? "pe-11" : "pe-3"} [&::-webkit-search-cancel-button]:hidden`}
        {...rest}
      />
      {value && (
        <button
          type="button"
          aria-label={t.clearSearch}
          // The keyboard of a phone stays open when the focus never leaves the field.
          onPointerDown={(event) => event.preventDefault()}
          onClick={() => {
            onChange("");
            box.current?.querySelector("input")?.focus();
          }}
          className="absolute end-0 top-0 grid size-11 place-items-center rounded-lg text-muted hover:text-ink"
        >
          <XMarkIcon className="size-5" />
        </button>
      )}
    </div>
  );
}

/** A name, with the part that the search found marked. */
export function Marked({ text, query }: { text: string; query: string }) {
  if (!query.trim()) return text;
  return markParts(text, query).map((part, i) =>
    part.found ? (
      <mark key={i} className="rounded-sm bg-sun/45 text-inherit">
        {part.text}
      </mark>
    ) : (
      part.text
    ),
  );
}
