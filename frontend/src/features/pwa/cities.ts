"use client";

import { loadCity, placeApi } from "@/features/cities/cities";
import { postsApi } from "@/features/content/PostList";
import { api } from "@/lib/api";
import type { Locale } from "@/lib/i18n";
import type { MapArea } from "@/lib/types";
import { firstPage } from "@/lib/usePages";
import { canSave, loadedFiles, tellWorker } from "./worker";

const cacheOf = (slug: string) => `city-${slug}`;
const wholeKey = "/whole";
const day = 86_400_000;

export type SavedCity = { slug: string; /** Whether every open neighbourhood is there, or only those that somebody opened. */ whole: boolean; bytes: number; savedAt: string };

const keep = (slug: string, language: Locale) => tellWorker("city", { slug, language, files: loadedFiles() });

/** Saves the map of a city that somebody opened. Once a day is enough, because scores are saved on their own. */
export async function keepOpened(slug: string, language: Locale) {
  if (!canSave()) return;
  const page = await (await caches.has(cacheOf(slug)) ? await caches.open(cacheOf(slug)) : undefined)?.match(`/${slug}?language=${language}`);
  if (page && Date.now() - new Date(page.headers.get("Date") ?? 0).getTime() < day) return;
  await keep(slug, language);
}

/** Saves every open neighbourhood of a city with its newest posts. `onProgress` goes from 0 to 1. */
export async function saveCity(slug: string, language: Locale, onProgress: (part: number) => void) {
  await loadCity(slug);
  if (!(await keep(slug, language))) throw new Error("not saved");
  const areas = await api.get<MapArea[]>(`/cities/${slug}/map`);
  const paths = areas
    .filter((area) => area.status === "open")
    .map((area) => ({ city_slug: slug, neighborhood_slug: area.slug }))
    .flatMap((place) => [placeApi(place), firstPage(postsApi(place))]);
  // The service worker saves each answer on its way here. A few at a time, so that the site stays quick for everybody.
  let done = 0;
  const next = paths.values();
  await Promise.all(
    Array.from({ length: 4 }, async () => {
      for (const path of next) {
        await api.get(path);
        onProgress(++done / paths.length);
      }
    }),
  );
  await (await caches.open(cacheOf(slug))).put(wholeKey, new Response(new Date().toISOString()));
}

export const removeCity = (slug: string) => caches.delete(cacheOf(slug));

/** What is on this device now. */
export async function savedCities(): Promise<SavedCity[]> {
  if (!canSave()) return [];
  const names = (await caches.keys()).filter((name) => name.startsWith("city-"));
  const cities = await Promise.all(
    names.map(async (name) => {
      const slug = name.slice("city-".length);
      const cache = await caches.open(name);
      const answers = await Promise.all((await cache.keys()).map((request) => cache.match(request)));
      const bytes = (await Promise.all(answers.map(async (answer) => (await answer!.blob()).size))).reduce((sum, size) => sum + size, 0);
      const map = await cache.match(`/api/cities/${slug}/map`);
      return { slug, bytes, whole: Boolean(await cache.match(wholeKey)), savedAt: map?.headers.get("X-Saved-At") ?? "" };
    }),
  );
  return cities.filter((city) => city.savedAt);
}
