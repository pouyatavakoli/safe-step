import type { LandmarkName } from "./drawings";
import { contains, type Point, type Ring } from "./geometry";
import data from "./tehran.json";
import { tehranLandmarks } from "./tehranLandmarks";

export type Land = "forest" | "meadow" | "wheat" | "brick" | "stone" | "sand";

export type Feature = "park" | "farm" | "factory" | "train" | "market" | "campus" | "sport" | "water" | "ruins";

export type Place = {
  slug: string;
  en: string;
  fa: string;
  district: number;
  /** A point well inside the shape, where the score token stands. */
  centre: Point;
  land: Land;
  /** What stands out there in real life. */
  has: Feature[];
  /** The outline, largest part first. */
  rings: Ring[];
};

export type Landmark = {
  kind: LandmarkName;
  at: Point;
  en: string;
  fa: string;
  /** The neighbourhood, for a landmark that stands just outside every tile. */
  slug?: string;
  /** For places that are older than the common era: what happened there. */
  ancient?: { en: string; fa: string };
};

/** Tehran, from OpenStreetMap (ODbL). Every map must show the credit. See docs/FRONTEND.md. */
export const places = (data as unknown as { neighborhoods: Place[] }).neighborhoods;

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

/** The landmarks, each with the neighbourhood it stands in. */
export const landmarks = tehranLandmarks.map((landmark) => ({ ...landmark, slug: landmark.slug ?? places.find((place) => place.rings.some((ring) => contains(ring, landmark.at)))?.slug }));
export const landmarksIn = (slug: string) => landmarks.filter((landmark) => landmark.slug === slug);
