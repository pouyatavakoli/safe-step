"use client";

import { useSearchParams } from "next/navigation";
import { findPlace } from "./city";

/** The chosen neighbourhood lives in the address, so links and the back button work. */
export function useSelectedPlace() {
  const slug = useSearchParams().get("place");
  const place = slug ? (findPlace(slug) ?? null) : null;
  const select = (next: string | null) => window.history.pushState(null, "", next ? `/?place=${next}` : "/");
  return { place, select };
}
