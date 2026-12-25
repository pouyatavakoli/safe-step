"use client";

import { useMessages } from "@/lib/i18n/client";
import { shared } from "./messages";
import { useToast } from "./Toast";

/** Opens the share menu of the phone. Other devices copy the link. */
export function useShare() {
  const t = useMessages(shared);
  const toast = useToast();
  return async (path: string, title: string) => {
    const url = new URL(path, window.location.origin).href;
    try {
      if (navigator.share) return await navigator.share({ title, url });
      await navigator.clipboard.writeText(url);
      toast(t.copied);
    } catch (error) {
      // Closing the share menu is not a problem to report.
      if ((error as Error).name !== "AbortError") toast(url);
    }
  };
}
