"use client";

import { use } from "react";
import type { CityMap } from "@/features/map/city";
import { tileCity } from "@/features/map/tiles";
import type { MapArea } from "@/lib/types";
import { hasMap, loadCity, placeName } from "./cities";

/**
 * The shapes of a city. The nearest Suspense waits for them. A city that nobody has drawn gets a tile for each of
 * its `areas`, and has no places without them.
 */
export function useCity(slug: string, areas?: readonly MapArea[]): CityMap {
  const drawn = use(loadCity(slug));
  if (hasMap(slug) || !areas) return drawn;
  return tileCity(slug, areas.map((area) => ({ slug: area.slug, name: placeName({ city_slug: slug, neighborhood_slug: area.slug, neighborhood_name: area.name }, "en") })));
}
