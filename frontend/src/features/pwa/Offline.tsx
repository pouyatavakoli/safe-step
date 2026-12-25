"use client";

import { useEffect, useState } from "react";
import { cityPath } from "@/features/cities/cities";
import { useCityName } from "@/features/cities/useCityName";
import { savedCities, type SavedCity } from "./cities";
import { Button } from "@/components/Button";
import { EmptyState } from "@/components/EmptyState";
import { useMessages } from "@/lib/i18n/client";
import { pwaMessages } from "./messages";

/** Shown at any address that cannot be reached. It opens the wanted page once the connection is back. */
export function Offline() {
  const t = useMessages(pwaMessages);
  const nameOf = useCityName();
  const [saved, setSaved] = useState<SavedCity[]>([]);
  useEffect(() => void savedCities().then(setSaved, () => {}), []);
  useEffect(() => {
    // Browsers say "online" as soon as there is any network, and sometimes without one. Only an answer proves it.
    // Saved files never answer a HEAD request.
    const again = () =>
      void fetch("/manifest.webmanifest", { method: "HEAD", cache: "no-store" }).then(
        ({ ok }) => ok && window.location.reload(),
        () => {},
      );
    window.addEventListener("online", again);
    return () => window.removeEventListener("online", again);
  }, []);
  return (
    <EmptyState title={t.offlineLead}>
      <p>{t.waiting}</p>
      <div className="flex flex-wrap justify-center gap-2">
        <Button onClick={() => window.location.reload()}>{t.retry}</Button>
        {/* Without a connection only a full page load can come from the device. */}
        {/* eslint-disable-next-line @next/next/no-location-assign-relative-destination */}
        <Button variant="plain" onClick={() => (window.history.length > 1 ? window.history.back() : window.location.assign("/"))}>
          {t.back}
        </Button>
      </div>
      {saved.length > 0 && (
        <nav aria-label={t.maps} className="mt-4">
          <p>{t.savedHere}</p>
          <ul className="mt-1 flex flex-wrap justify-center gap-x-5">
            {saved.map(({ slug }) => (
              <li key={slug}>
                {/* A full page load, because only that can come from the device. */}
                <a href={cityPath(slug)} className="link inline-flex min-h-11 items-center font-semibold">
                  {nameOf({ slug })}
                </a>
              </li>
            ))}
          </ul>
        </nav>
      )}
    </EmptyState>
  );
}
