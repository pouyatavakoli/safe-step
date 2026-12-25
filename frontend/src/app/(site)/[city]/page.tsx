import type { Metadata } from "next";
import { notFound } from "next/navigation";
import { Suspense } from "react";
import { cityName, hasMap } from "@/features/cities/cities";
import { Loading } from "@/components/Status";
import { MapView } from "@/features/map/MapView";
import { mapMessages } from "@/features/map/messages";
import { getLocale } from "@/lib/i18n/server";

/** The city in the address, or the "not found" page. */
async function cityOf({ params }: PageProps<"/[city]">) {
  const { city } = await params;
  if (!hasMap(city)) notFound();
  return city;
}

export async function generateMetadata(props: PageProps<"/[city]">): Promise<Metadata> {
  const [city, locale] = [await cityOf(props), await getLocale()];
  return { title: mapMessages[locale].title(cityName(city, locale)) };
}

export default async function CityPage(props: PageProps<"/[city]">) {
  const [city, locale] = [await cityOf(props), await getLocale()];
  return (
    <main id="main" className="relative h-[calc(100dvh-var(--head)-var(--bar))] overflow-hidden">
      <h1 className="sr-only">{mapMessages[locale].title(cityName(city, locale))}</h1>
      <Suspense fallback={<Loading fill />}>
        <MapView key={city} city={city} />
      </Suspense>
    </main>
  );
}
