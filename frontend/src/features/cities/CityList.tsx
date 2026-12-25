"use client";

import { LockClosedIcon } from "@heroicons/react/24/outline";
import Link from "next/link";
import { useId } from "react";
import { Loading, LoadError } from "@/components/Status";
import { BoardPicture } from "@/features/map/BoardPicture";
import { useFormat, useMessages } from "@/lib/i18n/client";
import type { City } from "@/lib/types";
import { useApi } from "@/lib/useApi";
import { cityPath } from "./cities";
import { cityMessages } from "./messages";
import { useCityName } from "./useCityName";

export function CityList() {
  const t = useMessages(cityMessages);
  const format = useFormat();
  const nameOf = useCityName();
  const { data: cities, error, reload } = useApi<City[]>("/cities");
  if (error) return <LoadError error={error} retry={reload} />;
  if (!cities) return <Loading />;
  const frame = "overflow-hidden rounded-xl border border-line bg-paper";
  return (
    <ul className="mt-6 grid grid-cols-1 gap-4 sm:grid-cols-3">
      {cities.map((city) =>
        city.status === "open" ? (
          <li key={city.id} className="col-span-full">
            <Link href={cityPath(city.slug)} className={`group block ${frame} hover:border-teal`}>
              <div className="relative h-60 md:h-96">
                <BoardPicture city={city.slug} />
              </div>
              <div className="flex items-center justify-between gap-4 p-4">
                <div className="sm:flex sm:items-center sm:gap-4">
                  <h2 className="text-xl">{nameOf(city)}</h2>
                  <p className="text-muted">{t.open(format.number(city.open_count))}</p>
                </div>
                <span className="link shrink-0 group-hover:text-ink">{t.visit}</span>
              </div>
            </Link>
          </li>
        ) : (
          <li key={city.id} className={`max-sm:flex ${frame}`}>
            <FaceDown />
            <div className="p-4">
              <h2 className="text-lg">{nameOf(city)}</h2>
              <p className="flex items-center gap-2 text-[15px] text-muted">
                <LockClosedIcon className="size-4 shrink-0" />
                {t.locked}
              </p>
            </div>
          </li>
        ),
      )}
    </ul>
  );
}

/** The back of a tile, for a city that is still a surprise. */
function FaceDown() {
  const id = useId();
  return (
    <svg className="h-28 w-full bg-teal-bright max-sm:h-20 max-sm:w-28 max-sm:shrink-0" aria-hidden="true">
      <pattern id={id} width="28" height="32" patternUnits="userSpaceOnUse" patternTransform="scale(1.4)">
        <path
          d="M14 5l2.6 5.4L22 8l-2.4 5.4L25 16l-5.4 2.6L22 24l-5.4-2.4L14 27l-2.6-5.4L6 24l2.4-5.4L3 16l5.4-2.6L6 8l5.4 2.4Z"
          fill="none"
          stroke="var(--color-paper)"
          strokeOpacity=".45"
        />
      </pattern>
      <rect width="100%" height="100%" fill={`url(#${id})`} />
    </svg>
  );
}
