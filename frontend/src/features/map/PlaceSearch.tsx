"use client";

import { LockClosedIcon, MagnifyingGlassIcon } from "@heroicons/react/24/outline";
import { usePathname } from "next/navigation";
import { useEffect, useId, useRef, useState, type KeyboardEvent } from "react";
import { inputClass } from "@/components/Field";
import { cityOnMap, searchCity } from "@/features/cities/cities";
import { useFormat, useLocale, useMessages } from "@/lib/i18n/client";
import type { MapArea } from "@/lib/types";
import { useApi } from "@/lib/useApi";
import { mapMessages } from "./messages";
import { showPlace } from "./useSelectedPlace";

const maxResults = 8;

/** Finds a neighbourhood by name. It appears in the header of the map page. */
export function PlaceSearch() {
  const city = cityOnMap(usePathname());
  return city ? <SearchBox key={city} slug={city} /> : null;
}

function SearchBox({ slug }: { slug: string }) {
  const t = useMessages(mapMessages);
  const format = useFormat();
  const locale = useLocale();
  const id = useId();
  const [query, setQuery] = useState("");
  const [used, setUsed] = useState(false);
  const [open, setOpen] = useState(false);
  const [active, setActive] = useState(0);
  const { data: areas } = useApi<MapArea[]>(used ? `/cities/${slug}/map` : null);
  const isOpen = (slug: string) => areas?.find((area) => area.slug === slug)?.status === "open";
  const results = searchCity(slug, query)
    .sort((a, b) => Number(isOpen(b.slug) ?? false) - Number(isOpen(a.slug) ?? false))
    .slice(0, maxResults);
  const shown = open && query.trim() !== "";

  // On a slow phone people type before the page is ready. This picks up what they wrote.
  const input = useRef<HTMLInputElement>(null);
  useEffect(() => {
    const field = input.current!;
    if (!field.value) return;
    setQuery(field.value);
    setUsed(true);
    setOpen(document.activeElement === field);
  }, []);

  function choose(place: string) {
    showPlace(slug, place);
    setQuery("");
    setOpen(false);
  }

  function keyDown(event: KeyboardEvent) {
    if (event.key === "Escape") setOpen(false);
    if (event.key === "Enter" && shown && results[active]) {
      event.preventDefault();
      choose(results[active].slug);
    }
    if ((event.key === "ArrowDown" || event.key === "ArrowUp") && results.length) {
      event.preventDefault();
      setActive((active + (event.key === "ArrowDown" ? 1 : -1) + results.length) % results.length);
    }
  }

  return (
    <div className="relative min-w-0 flex-1 md:max-w-sm">
      <MagnifyingGlassIcon className="pointer-events-none absolute start-3 top-3 size-5 text-muted" />
      <input
        ref={input}
        type="search"
        role="combobox"
        aria-label={t.search}
        aria-expanded={shown}
        aria-controls={`${id}-list`}
        aria-autocomplete="list"
        aria-activedescendant={shown && results[active] ? `${id}-${results[active].slug}` : undefined}
        placeholder={t.search}
        autoComplete="off"
        value={query}
        onFocus={() => {
          setUsed(true);
          setOpen(true);
        }}
        onBlur={() => setOpen(false)}
        onChange={(event) => {
          setQuery(event.target.value);
          setActive(0);
          setOpen(true);
        }}
        onKeyDown={keyDown}
        className={`${inputClass} ps-10`}
      />
      <ul
        id={`${id}-list`}
        role="listbox"
        aria-label={t.search}
        hidden={!shown}
        className="absolute inset-x-0 top-full z-40 mt-2 max-h-96 overflow-auto rounded-xl border border-line bg-paper p-1.5 shadow-lg"
      >
        {results.map((place, i) => (
          <li
            key={place.slug}
            id={`${id}-${place.slug}`}
            role="option"
            aria-selected={i === active}
            // Keeps the focus in the field, so the list is still there when the click arrives.
            onPointerDown={(event) => event.preventDefault()}
            onClick={() => choose(place.slug)}
            onPointerEnter={() => setActive(i)}
            className="flex min-h-11 cursor-pointer items-center gap-2.5 rounded-lg px-3 aria-selected:bg-wash"
          >
            <span>{locale === "fa" ? place.fa : place.en}</span>
            <span className="ms-auto flex items-center gap-2 whitespace-nowrap text-sm text-muted">
              {place.district && t.district(format.number(place.district))}
              {areas && !isOpen(place.slug) && (
                <>
                  <LockClosedIcon className="size-4" />
                  <span className="sr-only">{t.notOpen}</span>
                </>
              )}
            </span>
          </li>
        ))}
        {!results.length && (
          <li role="option" aria-selected="false" aria-disabled="true" className="px-3 py-2 text-muted">
            {t.noResults}
          </li>
        )}
      </ul>
    </div>
  );
}
