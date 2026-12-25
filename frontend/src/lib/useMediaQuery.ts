"use client";

import { useSyncExternalStore } from "react";

/** Tells whether a CSS media query matches now. False on the server. */
export function useMediaQuery(query: string): boolean {
  return useSyncExternalStore(
    (changed) => {
      const list = window.matchMedia(query);
      list.addEventListener("change", changed);
      return () => list.removeEventListener("change", changed);
    },
    () => window.matchMedia(query).matches,
    () => false,
  );
}

/** Phones held upright. The same limit as `md` in the style sheets. */
export const usePhone = () => useMediaQuery("(max-width: 767px)");
