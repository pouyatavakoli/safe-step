"use client";

import { useSearchParams } from "next/navigation";
import { cityPath, placePath } from "@/features/cities/cities";
import type { CityMap } from "./city";

/** Opens a neighbourhood on the map page without loading the page again. */
export const showPlace = (city: string, slug: string | null) =>
  window.history.pushState(null, "", slug ? placePath({ city_slug: city, neighborhood_slug: slug }) : cityPath(city));

/** The chosen neighbourhood lives in the address, so links and the back button work. */
export function useSelectedPlace(city: CityMap) {
  const slug = useSearchParams().get("place");
  return slug ? (city.find(slug) ?? null) : null;
}
