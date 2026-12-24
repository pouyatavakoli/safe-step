"use client";

import { ArrowsPointingInIcon, MinusIcon, MoonIcon, PlusIcon, SunIcon } from "@heroicons/react/24/outline";
import { useState } from "react";
import { EmptyState } from "@/components/EmptyState";
import { Loading, LoadError } from "@/components/Status";
import { useToast } from "@/components/Toast";
import { ApiError } from "@/lib/api";
import { PlacePanel } from "@/features/neighborhoods/PlacePanel";
import { useFormat, useMessages } from "@/lib/i18n/client";
import type { MapArea } from "@/lib/types";
import { useApi } from "@/lib/useApi";
import { Board } from "./Board";
import { mapMessages, type Time } from "./messages";
import { usePlaceName } from "./usePlaceName";
import { showPlace, useSelectedPlace } from "./useSelectedPlace";

const box = "rounded-xl border border-line bg-paper";
const control =
  "flex min-h-11 min-w-11 items-center justify-center gap-2 rounded-lg px-2.5 font-semibold hover:bg-wash aria-pressed:bg-ink aria-pressed:text-white";

export function MapView() {
  const t = useMessages(mapMessages);
  const nameOf = usePlaceName();
  const toast = useToast();
  const [time, setTime] = useState<Time>("day");
  const place = useSelectedPlace();
  const { data: areas, error, reload } = useApi<MapArea[]>("/cities/tehran/map");

  function choose(slug: string, open: boolean) {
    if (open) showPlace(slug);
    else toast(t.locked(nameOf(slug)));
  }

  if (!areas) {
    return (
      <div className="page">
        {!error ? (
          <Loading />
        ) : error instanceof ApiError && error.code === "not_found" ? (
          <EmptyState title={t.closed} />
        ) : (
          <LoadError error={error} retry={reload} />
        )}
      </div>
    );
  }

  const status = areas.find((area) => area.slug === place?.slug)?.status;
  return (
    <div className="flex h-full flex-col-reverse md:flex-row">
      {place && <PlacePanel key={place.slug} place={place} locked={status !== "open"} onClose={() => showPlace(null)} onChanged={reload} />}
      <div className="relative min-w-0 flex-1">
        <Board
          areas={areas}
          label={t.board}
          time={time}
          selected={place?.slug ?? null}
          onChoose={choose}
          controls={(camera) => (
            <>
              <Legend time={time} hidden={place !== null} />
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
      </div>
    </div>
  );
}

function Legend({ time, hidden }: { time: Time; hidden: boolean }) {
  const t = useMessages(mapMessages);
  const format = useFormat();
  return (
    <div
      className={`absolute start-3 flex items-center gap-5 px-3.5 py-2 text-sm text-muted max-md:top-3 md:bottom-7 md:start-5 ${box} ${hidden ? "max-lg:hidden" : ""}`}
    >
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
