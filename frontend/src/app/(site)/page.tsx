import type { Metadata } from "next";
import { Suspense } from "react";
import { MapView } from "@/features/map/MapView";
import { mapMessages } from "@/features/map/messages";
import { getLocale } from "@/lib/i18n/server";

export async function generateMetadata(): Promise<Metadata> {
  return { title: mapMessages[await getLocale()].title };
}

export default async function HomePage() {
  const t = mapMessages[await getLocale()];
  return (
    <main id="main" className="relative h-[calc(100dvh-var(--head)-var(--bar))] overflow-hidden">
      <h1 className="sr-only">{t.title}</h1>
      <Suspense>
        <MapView />
      </Suspense>
    </main>
  );
}
