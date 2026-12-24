"use client";

import { useSearchParams } from "next/navigation";
import { findPlace } from "./city";

/** Opens a neighbourhood on the map page without loading the page again. */
export const showPlace = (slug: string | null) => window.history.pushState(null, "", slug ? `/?place=${slug}` : "/");

/** The chosen neighbourhood lives in the address, so links and the back button work. */
export function useSelectedPlace() {
  const slug = useSearchParams().get("place");
  return slug ? (findPlace(slug) ?? null) : null;
}
