import type { MapArea } from "@/lib/types";
import { makeCity, type CityMap, type Land, type Place } from "./city";
import type { Point } from "./geometry";

/* Six-sided tiles for cities without a drawn map. They say which neighbourhoods there are, not where they are. */

/** From the middle of a tile to its corners. */
const radius = 52;
const width = radius * Math.sqrt(3);
const lands: Land[] = ["meadow", "wheat", "brick", "sand", "stone", "forest"];

/** The same word always gives the same number. */
const numberOf = (word: string) => [...word].reduce((sum, letter) => (sum * 31 + letter.codePointAt(0)!) >>> 0, 7);

function tile(slug: string, name: string, centre: Point): Place {
  const corners = Array.from({ length: 6 }, (_, i): Point => {
    const angle = (Math.PI / 180) * (60 * i - 90);
    return [centre[0] + radius * Math.cos(angle), centre[1] + radius * Math.sin(angle)];
  });
  return { slug, en: name, fa: name, centre, land: lands[numberOf(slug) % lands.length]!, has: [], rings: [corners] };
}

/** One tile on its own, for a drawing of a single neighbourhood. */
export const loneTile = (slug: string) => tile(slug, slug, [radius * 2, radius * 2]);

type Named = Pick<MapArea, "slug"> & { name: string };
const known = new Map<string, { key: string; city: CityMap }>();

/** A board with one tile for each neighbourhood, in rows and sorted by name. The same list gives the same board. */
export function tileCity(slug: string, areas: readonly Named[]): CityMap {
  const sorted = [...areas].sort((a, b) => a.name.localeCompare(b.name, "en") || (a.slug < b.slug ? -1 : 1));
  const key = JSON.stringify(sorted.map((area) => [area.slug, area.name]));
  const before = known.get(slug);
  if (before?.key === key) return before.city;

  const columns = Math.ceil(Math.sqrt(sorted.length * 1.2));
  const places = sorted.map((area, i) => {
    const row = Math.floor(i / columns);
    return tile(area.slug, area.name, [width * (1 + (i % columns) + (row % 2) / 2), radius * (2 + row * 1.5)]);
  });
  const city = makeCity({ slug, places, landmarks: [], ...bare });
  known.set(slug, { key, city });
  return city;
}

/** No mountains and no sleeping cat, because nobody has said where they are. */
export const bare = { ridge: { name: "", from: 0, to: 0, height: 0, side: "north" as const }, mascot: { home: "", says: { en: "", fa: "" } } };
