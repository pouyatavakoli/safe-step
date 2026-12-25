import type { LandmarkName } from "./drawings";
import { contains, type Point, type Ring } from "./geometry";

export type Land = "forest" | "meadow" | "wheat" | "brick" | "stone" | "sand";

export type Feature = "park" | "farm" | "factory" | "train" | "market" | "campus" | "sport" | "water" | "ruins";

export type Place = {
  slug: string;
  en: string;
  fa: string;
  /** Not every city has districts in its map data. */
  district?: number;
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

/** Prepares a search by name in every language. Names that start with the text come first. */
export function searchIn<T extends { en: string; fa: string }>(places: readonly T[]) {
  const index = places.map((place) => ({ place, text: searchable(`${place.en} ${place.fa}`) }));
  return (query: string): T[] => {
    const wanted = searchable(query);
    if (!wanted) return [];
    const rank = (text: string) => (` ${text}`.includes(` ${wanted}`) ? 0 : 1);
    return index
      .filter(({ text }) => text.includes(wanted))
      .sort((a, b) => rank(a.text) - rank(b.text))
      .map(({ place }) => place);
  };
}

/** A famous place far outside the city. It stands in its real direction, but closer than it is. */
export type Horizon = { kind: LandmarkName; at: Point; en: string; fa: string; /** The real distance from the middle of the city, in a straight line. */ kilometres: number };

/** The mountains behind a city. */
export type Ridge = {
  /** Any word. The same word always draws the same peaks. */
  name: string;
  /** Where the row starts and ends, from left to right. */
  from: number;
  to: number;
  /** 1 for the Alborz above Tehran. */
  height: number;
  /** Which edge of the city the mountains follow. Those in the south stand in front of it, and cover no neighbourhood. */
  side: "north" | "south";
  /** Puts the mountains on a long rock of their own, for cities with open space at that edge. */
  rock?: boolean;
};

type Source = {
  slug: string;
  places: Place[];
  landmarks: Landmark[];
  ridge: Ridge;
  horizon?: Horizon[];
  /** The neighbourhood where the sleeping cat lives, and what it says when it wakes up. */
  mascot: { home: string; says: { en: string; fa: string } };
  /** Where the taxi waits until a visitor chooses a place. */
  taxi: string;
};

export type CityMap = ReturnType<typeof makeCity>;

/** Everything that the map needs to know about one city. */
export function makeCity({ slug, places, landmarks: known, ridge, horizon = [], mascot, taxi }: Source) {
  const bySlug = new Map(places.map((place) => [place.slug, place]));
  /** The landmarks, each with the neighbourhood it stands in. */
  const landmarks = known.map((landmark) => ({ ...landmark, slug: landmark.slug ?? places.find((place) => place.rings.some((ring) => contains(ring, landmark.at)))?.slug }));
  return {
    slug,
    places,
    landmarks,
    ridge,
    horizon,
    mascot,
    taxi,
    /** Its districts in order. Empty when the map data has none. */
    districts: [...new Set(places.flatMap((place) => place.district ?? []))].sort((a, b) => a - b),
    find: (place: string) => bySlug.get(place),
    landmarksIn: (place: string) => landmarks.filter((landmark) => landmark.slug === place),
    search: searchIn(places),
  };
}
