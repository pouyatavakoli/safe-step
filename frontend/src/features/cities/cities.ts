import { searchIn, type CityMap } from "@/features/map/city";
import type { Locale } from "@/lib/i18n";
import { matches, searchable } from "@/lib/text";
import type { PlaceRef } from "@/lib/types";
import names from "./maps/names.json";

/** Every city that has a map. To add one, follow "Add a city" in docs/FRONTEND.md. */
const maps: Record<string, () => Promise<{ default: CityMap }>> = {
  tehran: () => import("./maps/tehran"),
  hamedan: () => import("./maps/hamedan"),
  shiraz: () => import("./maps/shiraz"),
};

export const firstCity = "tehran";
export const hasMap = (slug: string) => Object.hasOwn(maps, slug);

/** React reads `status` and `value`. With them, a city that is ready already appears at once. */
type Loading = Promise<CityMap> & { status?: "fulfilled"; value?: CityMap };
const loading = new Map<string, Loading>();
/** Loads the shapes of one city, once. */
export function loadCity(slug: string): Promise<CityMap> {
  const known = loading.get(slug);
  if (known) return known;
  const city: Loading = maps[slug]!().then((module) => module.default);
  loading.set(slug, city);
  city.then(
    (value) => Object.assign(city, { status: "fulfilled", value }),
    // After a lost connection, the next visit tries again.
    () => loading.delete(slug),
  );
  return city;
}

/** The API stores one name for each city. These are the names in the other languages. */
const translated: Partial<Record<Locale, Record<string, string>>> = {
  fa: { tehran: "تهران", hamedan: "همدان", shiraz: "شیراز", isfahan: "اصفهان", tabriz: "تبریز", yazd: "یزد" },
};
const capital = (slug: string) => slug.charAt(0).toUpperCase() + slug.slice(1);
export const cityName = (slug: string, locale: Locale, name = capital(slug)) => translated[locale]?.[slug] ?? name;

type Names = Record<string, Record<string, [en: string, fa: string, district?: number]>>;
const namesOf = (city: string) => (names as unknown as Names)[city] ?? {};
const searches = new Map<string, ReturnType<typeof searchIn<{ slug: string; en: string; fa: string; district?: number }>>>();
/** Every city with a map. */
export const mappedCities = Object.keys(maps);
/** Finds neighbourhoods by name in every city. The name of a city may be part of the search. */
export function searchPlaces(query: string): { city: string; slug: string }[] {
  const text = searchable(query);
  return mappedCities.flatMap((city) => {
    const words = [cityName(city, "en"), cityName(city, "fa")].map(searchable);
    const rest = words.reduce((left, word) => ` ${left} `.replace(` ${word} `, " ").trim(), text);
    // Only the name of a city is a search for the city, not for everything in it.
    const found = searchCity(city, text);
    return (found.length || !rest || rest === text ? found : searchCity(city, rest)).map(({ slug }) => ({ city, slug }));
  });
}
/** Finds cities by name in every language, also those without a map. */
export const citiesByName = (query: string) => Object.keys(translated.fa!).filter((slug) => matches(query, cityName(slug, "en"), cityName(slug, "fa")));
/** Finds neighbourhoods by name without loading the shapes of the city. */
export function searchCity(city: string, query: string) {
  if (!searches.has(city)) searches.set(city, searchIn(Object.entries(namesOf(city)).map(([slug, [en, fa, district]]) => ({ slug, en, fa, district }))));
  return searches.get(city)!(query);
}

export const hasPlace = ({ city_slug, neighborhood_slug }: PlaceRef) => Object.hasOwn(namesOf(city_slug), neighborhood_slug);
/** The name of a neighbourhood, without its shape. */
export function placeName({ city_slug, neighborhood_slug }: PlaceRef, locale: Locale): string {
  return namesOf(city_slug)[neighborhood_slug]?.[locale === "fa" ? 1 : 0] ?? neighborhood_slug;
}

/* Addresses */
export const cityPath = (city: string) => `/${city}`;
export const placePath = ({ city_slug, neighborhood_slug }: PlaceRef) => `/${city_slug}?place=${neighborhood_slug}`;
/** The map with the card of one cat open. */
export const catOnMap = (cat: { id: number; city_slug: string }) => `/${cat.city_slug}?cat=${cat.id}`;
/** The start of every API request about one neighbourhood. */
export const placeApi = ({ city_slug, neighborhood_slug }: PlaceRef) => `/cities/${city_slug}/neighborhoods/${neighborhood_slug}`;
export const samePlace = (a: PlaceRef, b: PlaceRef) => a.city_slug === b.city_slug && a.neighborhood_slug === b.neighborhood_slug;
/** The city whose map this address shows. */
export const cityOnMap = (path: string) => (hasMap(path.slice(1)) ? path.slice(1) : null);

export const cityCookie = "city";
/** The map opens in this city next time. */
export function rememberCity(slug: string) {
  document.cookie = `${cityCookie}=${slug}; path=/; max-age=31536000; samesite=lax`;
}
