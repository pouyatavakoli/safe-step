"use client";

import { Suspense, useMemo } from "react";
import type { Land } from "@/features/map/city";
import { bounds, outline } from "@/features/map/geometry";
import { useCity } from "./useCity";

/** The whole city in a few paths. It is much lighter than the map itself. */
export function CityShape({ city, className = "" }: { city: string; className?: string }) {
  return (
    <div aria-hidden="true" className={`overflow-hidden bg-teal ${className}`}>
      <Suspense>
        <Shape city={city} />
      </Suspense>
    </div>
  );
}

function Shape({ city: slug }: { city: string }) {
  const { places } = useCity(slug);
  const { box, lands } = useMemo(() => {
    const { left, top, right, bottom } = bounds(places.flatMap((place) => place.rings.flat()));
    const edge = (right - left) * 0.05;
    const byLand = new Map<Land, string>();
    for (const place of places) byLand.set(place.land, (byLand.get(place.land) ?? "") + outline(place.rings));
    return { box: `${left - edge} ${top - edge} ${right - left + 2 * edge} ${bottom - top + 2 * edge}`, lands: [...byLand] };
  }, [places]);
  return (
    <svg viewBox={box} preserveAspectRatio="xMidYMid meet" className="h-full w-full">
      {lands.map(([land, path]) => (
        <path key={land} d={path} fill={`var(--${land})`} stroke="var(--color-teal)" strokeWidth="0.35" vectorEffect="non-scaling-stroke" />
      ))}
    </svg>
  );
}
