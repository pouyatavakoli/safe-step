import type { Place } from "@/features/map/city";
import type { MapArea, Score } from "@/lib/types";

export type PlaceSort = "name" | "overall" | "night" | "theft_safety" | "rating_count";
export type ListedPlace = { place: Place; name: string; area: MapArea | undefined };

const valueOf = ({ area }: ListedPlace, sort: Exclude<PlaceSort, "name">) => {
  const score: Score | null | undefined = area?.score;
  return score?.[sort] ?? null;
};

/** Best first. Places without a score come after all others, and locked places after those. */
export function sortPlaces(rows: readonly ListedPlace[], sort: PlaceSort, locale: string): ListedPlace[] {
  const byName = new Intl.Collator(locale).compare;
  const locked = (row: ListedPlace) => Number(row.area?.status !== "open");
  return [...rows].sort((a, b) => {
    const open = locked(a) - locked(b);
    if (open || sort === "name") return open || byName(a.name, b.name);
    const [x, y] = [valueOf(a, sort), valueOf(b, sort)];
    if (x === null || y === null) return Number(x === null) - Number(y === null) || byName(a.name, b.name);
    return y - x || byName(a.name, b.name);
  });
}
