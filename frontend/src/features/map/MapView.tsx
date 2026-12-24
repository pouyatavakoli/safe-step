"use client";

import { ArrowsPointingInIcon, MinusIcon, MoonIcon, PlusIcon, SunIcon } from "@heroicons/react/24/outline";
import { useState } from "react";
import { EmptyState } from "@/components/EmptyState";
import { Loading, LoadError } from "@/components/Status";
import { useToast } from "@/components/Toast";
import { ApiError } from "@/lib/api";
import { useFormat, useLocale, useMessages } from "@/lib/i18n/client";
import type { MapArea } from "@/lib/types";
import { useApi } from "@/lib/useApi";
import { Board } from "./Board";
import { findPlace } from "./city";
import { mapMessages, type Time } from "./messages";
import { useSelectedPlace } from "./useSelectedPlace";

const box = "rounded-xl border border-line bg-paper";
const control = "flex min-h-11 min-w-11 items-center justify-center gap-2 rounded-lg px-2.5 font-semibold hover:bg-wash aria-pressed:bg-ink aria-pressed:text-white";

export function MapView() {
  const t = useMessages(mapMessages);
  const locale = useLocale();
  const toast = useToast();
  const [time, setTime] = useState<Time>("day");
  const { place, select } = useSelectedPlace();
  const { data: areas, error, reload } = useApi<MapArea[]>("/cities/tehran/map");
  const selected = place && areas?.some((area) => area.slug === place.slug && area.status === "open") ? place.slug : null;

  function choose(slug: string, open: boolean) {
    if (open) return select(slug);
    const locked = findPlace(slug)!;
    toast(t.locked(locale === "fa" ? locked.fa : locked.en));
  }

  if (!areas) {
    return (
      <div className="page">
        {!error ? <Loading /> : error instanceof ApiError && error.code === "not_found" ? <EmptyState title={t.closed} /> : <LoadError error={error} retry={reload} />}
      </div>
    );
  }

  return (
    <Board
      areas={areas}
      label={t.board}
      time={time}
      selected={selected}
      onChoose={choose}
      controls={(camera) => (
        <>
          <Legend time={time} hidden={Boolean(selected)} />
          <div className="absolute bottom-7 end-3 flex flex-wrap items-end justify-end gap-2 md:end-5">
            <div role="group" aria-label={t.time} className={`flex p-1 ${box}`}>
              <button type="button" aria-pressed={time === "day"} onClick={() => setTime("day")} className={control}>
                <SunIcon className="size-5" />
                {t.day}
              </button>
              <button type="button" aria-pressed={time === "night"} onClick={() => setTime("night")} className={control}>
                <MoonIcon className="size-5" />
                {t.night}
              </button>
            </div>
            <div className={`flex p-1 ${box}`}>
              <button type="button" aria-label={t.zoomIn} onClick={camera.zoomIn} className={control}>
                <PlusIcon className="size-5" />
              </button>
              <button type="button" aria-label={t.zoomOut} onClick={camera.zoomOut} className={control}>
                <MinusIcon className="size-5" />
              </button>
              <button type="button" aria-label={t.home} onClick={camera.home} className={control}>
                <ArrowsPointingInIcon className="size-5" />
              </button>
            </div>
          </div>
        </>
      )}
    />
  );
}

function Legend({ time, hidden }: { time: Time; hidden: boolean }) {
  const t = useMessages(mapMessages);
  const format = useFormat();
  return (
    <div className={`absolute start-3 flex items-center gap-5 px-3.5 py-2 text-sm text-muted max-md:top-3 md:bottom-7 md:start-5 ${box} ${hidden ? "max-lg:hidden" : ""}`}>
      <span className="flex items-center gap-2">
        <svg viewBox="-13 -13 26 28" className="h-7 w-6" aria-hidden="true">
          <circle cy="2" r="12" fill="var(--token-rim)" />
          <circle r="12" fill="var(--token-face)" />
          <text y="4.5" textAnchor="middle" fontSize="13" fontFamily="var(--font-display)" fill="var(--color-ink)">
            {format.score(4.2)}
          </text>
        </svg>
        {t.legend[time]}
      </span>
      <span className="flex items-center gap-2 max-md:hidden">
        <svg viewBox="0 0 26 8" className="h-2 w-6" fill="var(--color-accent)" aria-hidden="true">
          {[3, 8, 13, 18, 23].map((x) => (
            <circle key={x} cx={x} cy="4" r="2" />
          ))}
        </svg>
        {t.dots}
      </span>
    </div>
  );
}
