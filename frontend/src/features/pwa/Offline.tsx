"use client";

import { useEffect } from "react";
import { Button } from "@/components/Button";
import { EmptyState } from "@/components/EmptyState";
import { useMessages } from "@/lib/i18n/client";
import { pwaMessages } from "./messages";

/** Shown at any address that cannot be reached. It opens the wanted page once the connection is back. */
export function Offline() {
  const t = useMessages(pwaMessages);
  useEffect(() => {
    const again = () => window.location.reload();
    window.addEventListener("online", again);
    return () => window.removeEventListener("online", again);
  }, []);
  return (
    <EmptyState title={t.offlineLead}>
      <p>{t.waiting}</p>
      <div className="flex flex-wrap justify-center gap-2">
        <Button onClick={() => window.location.reload()}>{t.retry}</Button>
        <Button variant="plain" onClick={() => (window.history.length > 1 ? window.history.back() : (window.location.href = "/"))}>
          {t.back}
        </Button>
      </div>
    </EmptyState>
  );
}
