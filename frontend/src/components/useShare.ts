"use client";

import { useMessages } from "@/lib/i18n/client";
import { shared } from "./messages";
import { useToast } from "./Toast";

/** Copies text the old way. Browsers keep the clipboard and the share menu for HTTPS, and a test on a phone has none. */
function copyOldWay(text: string) {
  const before = document.activeElement as HTMLElement | null;
  const field = document.createElement("textarea");
  field.value = text;
  field.readOnly = true;
  field.className = "fixed top-0 opacity-0";
  // Behind an open window nothing can be selected.
  (before?.closest("dialog") ?? document.body).append(field);
  field.focus({ preventScroll: true });
  field.select();
  try {
    return document.execCommand("copy");
  } catch {
    return false;
  } finally {
    field.remove();
    before?.focus({ preventScroll: true });
  }
}

/** Opens the share menu of the phone. Other devices copy the link. */
export function useShare() {
  const t = useMessages(shared);
  const toast = useToast();
  return async (path: string, title: string) => {
    const url = new URL(path, window.location.origin).href;
    if (navigator.share) {
      try {
        return await navigator.share({ title, url });
      } catch (error) {
        // Closing the share menu is not a problem to report.
        if ((error as Error).name === "AbortError") return;
      }
    }
    let copied = false;
    try {
      await navigator.clipboard.writeText(url);
      copied = true;
    } catch {
      copied = copyOldWay(url);
    }
    toast(copied ? t.copied : t.copyYourself(url));
  };
}
