import { makeCity, searchIn, type CityMap } from "@/features/map/city";
import { bare } from "@/features/map/tiles";
import type { Locale } from "@/lib/i18n";
import { matches, searchable } from "@/lib/text";
import type { City, PlaceRef } from "@/lib/types";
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
/** Loads the shapes of one city, once. A city that nobody has drawn gives an empty map. */
export function loadCity(slug: string): Promise<CityMap> {
  const known = loading.get(slug);
  if (known) return known;
  const city: Loading = hasMap(slug) ? maps[slug]!().then((module) => module.default) : Promise.resolve(makeCity({ slug, places: [], landmarks: [], ...bare }));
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
/** "old-town" becomes "Old Town". */
const titleOf = (slug: string) => slug.split("-").map((word) => word.charAt(0).toUpperCase() + word.slice(1)).join(" ");
export const cityName = (slug: string, locale: Locale, name = titleOf(slug)) => translated[locale]?.[slug] ?? name;

/** The site has its own names for this city in every language, so the name in the API is not what people see. */
export const hasOwnName = (slug: string) => Object.hasOwn(translated.fa!, slug);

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
/** Finds cities by name in every language. */
export const citiesByName = (query: string, cities: readonly Pick<City, "slug" | "name">[]) => cities.filter(({ slug, name }) => matches(query, cityName(slug, "en", name), cityName(slug, "fa", name))).map(({ slug }) => slug);
/** The cities that people can find before the API has answered. */
export const knownCities = Object.keys(translated.fa!).map((slug) => ({ slug, name: titleOf(slug) }));
/** Finds neighbourhoods by name without loading the shapes of the city. */
export function searchCity(city: string, query: string) {
  if (!searches.has(city)) searches.set(city, searchIn(Object.entries(namesOf(city)).map(([slug, [en, fa, district]]) => ({ slug, en, fa, district }))));
  return searches.get(city)!(query);
}

export const hasPlace = ({ city_slug, neighborhood_slug }: PlaceRef) => Object.hasOwn(namesOf(city_slug), neighborhood_slug);
/** The name of a neighbourhood, without its shape. */
export function placeName({ city_slug, neighborhood_slug, neighborhood_name }: PlaceRef, locale: Locale): string {
  return namesOf(city_slug)[neighborhood_slug]?.[locale === "fa" ? 1 : 0] ?? neighborhood_name ?? titleOf(neighborhood_slug);
}

/* Addresses */
export const cityPath = (city: string) => `/${city}`;
export const placePath = ({ city_slug, neighborhood_slug }: PlaceRef) => `/${city_slug}?place=${neighborhood_slug}`;
/** The map with the card of one cat open. */
export const catOnMap = (cat: { id: number; city_slug: string }) => `/${cat.city_slug}?cat=${cat.id}`;
/** The start of every API request about one neighbourhood. */
export const placeApi = ({ city_slug, neighborhood_slug }: PlaceRef) => `/cities/${city_slug}/neighborhoods/${neighborhood_slug}`;
export const samePlace = (a: PlaceRef, b: PlaceRef) => a.city_slug === b.city_slug && a.neighborhood_slug === b.neighborhood_slug;
/** The first part of every address that is a page of its own. No city can be there. A test compares it with the pages. */
export const pages = ["about", "account", "admin", "api", "cats", "cities", "forgot-password", "help", "login", "neighborhoods", "notifications", "offline", "posts", "privacy", "register", "reset-password", "rules", "share", "terms", "users", "verify-email"];
/** What the API accepts as the address name of a city. */
export const isCitySlug = (slug: string) => /^[a-z0-9]+(-[a-z0-9]+)*$/.test(slug) && !pages.includes(slug);
/** The city whose map this address shows. */
export const cityOnMap = (path: string) => (isCitySlug(path.slice(1)) ? path.slice(1) : null);

export const cityCookie = "city";
/** The map opens in this city next time. */
export function rememberCity(slug: string) {
  document.cookie = `${cityCookie}=${slug}; path=/; max-age=31536000; samesite=lax`;
}
