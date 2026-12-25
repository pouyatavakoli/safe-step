"use client";

import { useEffect } from "react";

/** Asks before the page closes while somebody has text that is not sent yet. The browser chooses the words. */
export function useUnsent(unsent: boolean) {
  useEffect(() => {
    if (!unsent) return;
    const ask = (event: BeforeUnloadEvent) => event.preventDefault();
    window.addEventListener("beforeunload", ask);
    return () => window.removeEventListener("beforeunload", ask);
  }, [unsent]);
}
