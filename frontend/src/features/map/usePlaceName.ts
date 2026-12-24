"use client";

import { useCallback } from "react";
import { useLocale } from "@/lib/i18n/client";
import { findPlace } from "./city";

/** Returns a function that gives a neighbourhood's name in the chosen language. */
export function usePlaceName() {
  const locale = useLocale();
  return useCallback(
    (slug: string) => {
      const place = findPlace(slug);
      return place ? place[locale === "fa" ? "fa" : "en"] : slug;
    },
    [locale],
  );
}
