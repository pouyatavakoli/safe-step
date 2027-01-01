import { hasMap } from "@/features/cities/cities";
import { kilometresOnBoard } from "@/features/cities/world";
import type { CityMap, Place } from "@/features/map/city";
import { enoughScore } from "@/lib/score";
import type { MapArea } from "@/lib/types";

export type Nearby = { place: Place; score: number | null; kilometres: number };

/** The open neighbourhoods closest to one place, measured between their middles. None in a city without a map, because nobody knows what is near there. */
export function nearbyOpen(city: CityMap, from: Place, areas: readonly MapArea[], most = 3): Nearby[] {
  if (!hasMap(city.slug)) return [];
  return areas
    .flatMap((area) => {
      const place = area.status === "open" && area.slug !== from.slug && city.find(area.slug);
      return place ? [{ place, score: enoughScore(area.score), kilometres: kilometresOnBoard(city.slug, from.centre, place.centre) }] : [];
    })
    .sort((a, b) => a.kilometres - b.kilometres)
    .slice(0, most);
}
