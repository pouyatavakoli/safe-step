"use client";

import { useToast } from "@/components/Toast";
import { useMessages } from "@/lib/i18n/client";
import { contentMessages } from "./messages";
import { ActionButton } from "./PostCard";

/** Opens the share menu of the phone. Other devices copy the link. */
export function ShareButton({ path, title }: { path: string; title: string }) {
  const t = useMessages(contentMessages);
  const toast = useToast();
  async function share() {
    const url = new URL(path, window.location.origin).href;
    try {
      if (navigator.share) return await navigator.share({ title, url });
      await navigator.clipboard.writeText(url);
      toast(t.copied);
    } catch (error) {
      // Closing the share menu is not a problem to report.
      if ((error as Error).name !== "AbortError") toast(url);
    }
  }
  return <ActionButton onClick={() => void share()}>{t.share}</ActionButton>;
}
