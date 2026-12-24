import type { Point, Ring } from "./geometry";
import data from "./tehran.json";

export type Land = "forest" | "meadow" | "wheat" | "brick" | "stone" | "sand";

export type Place = {
  slug: string;
  en: string;
  fa: string;
  district: number;
  /** A point well inside the shape, where the score token stands. */
  centre: Point;
  land: Land;
  /** The outline, largest part first. */
  rings: Ring[];
};

type CityShapes = { landmarks: { kind: "milad" | "azadi"; at: Point }[]; neighborhoods: Place[] };

/** Tehran, from OpenStreetMap (ODbL). Every map must show the credit. See docs/FRONTEND.md. */
export const tehran = data as unknown as CityShapes;
export const places = tehran.neighborhoods;

const bySlug = new Map(places.map((place) => [place.slug, place]));
export const findPlace = (slug: string) => bySlug.get(slug);

/** Makes names easy to search: no case, no marks, and one form of the letters that Arabic and Persian keyboards type differently. */
export const searchable = (text: string) =>
  text
    .toLowerCase()
    .replace(/[يى]/g, "ی")
    .replace(/ك/g, "ک")
    .replace(/[أإآ]/g, "ا")
    .replace(/[\u064b-\u065f\u0640]/g, "")
    .replace(/[\s\u200c-]+/g, " ")
    .trim();

const index = places.map((place) => ({ place, text: searchable(`${place.en} ${place.fa}`) }));

export function searchPlaces(query: string): Place[] {
  const wanted = searchable(query);
  if (!wanted) return [];
  const rank = (text: string) => (` ${text}`.includes(` ${wanted}`) ? 0 : 1);
  return index
    .filter(({ text }) => text.includes(wanted))
    .sort((a, b) => rank(a.text) - rank(b.text))
    .map(({ place }) => place);
}
