"use client";

import { useSearchParams } from "next/navigation";
import { cityPath, placePath } from "@/features/cities/cities";
import type { CityMap } from "./city";

/** Opens a neighbourhood on the map page without loading the page again. */
export function showPlace(city: string, slug: string | null, { step = false }: { /** One of many steps, which "back" must not repeat. */ step?: boolean } = {}) {
  const address = slug ? placePath({ city_slug: city, neighborhood_slug: slug }) : cityPath(city);
  if (step) window.history.replaceState(null, "", address);
  else window.history.pushState(null, "", address);
}

/** The chosen neighbourhood lives in the address, so links and the back button work. */
export function useSelectedPlace(city: CityMap) {
  const slug = useSearchParams().get("place");
  return slug ? (city.find(slug) ?? null) : null;
}
