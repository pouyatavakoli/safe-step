"use client";

import { useCallback } from "react";
import { cityName, placeName } from "@/features/cities/cities";
import { useLocale } from "@/lib/i18n/client";
import type { PlaceRef } from "@/lib/types";

/** Returns a function that gives a neighbourhood's name in the chosen language. */
export function usePlaceName() {
  const locale = useLocale();
  return useCallback((place: PlaceRef) => placeName(place, locale), [locale]);
}

/** The same, with the city, for lists that mix cities. */
export function useFullPlaceName() {
  const locale = useLocale();
  return useCallback((place: PlaceRef) => `${placeName(place, locale)}${locale === "fa" ? "،" : ","} ${cityName(place.city_slug, locale)}`, [locale]);
}
