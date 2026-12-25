import type { Metadata } from "next";
import { notFound } from "next/navigation";
import { Suspense } from "react";
import { shared } from "@/components/messages";
import { sharePicture } from "@/lib/share";
import { cityName, hasMap, hasPlace, placeName } from "@/features/cities/cities";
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
  const { place } = await props.searchParams;
  const t = mapMessages[locale];
  const name = cityName(city, locale);
  const ref = { city_slug: city, neighborhood_slug: String(place) };
  const known = typeof place === "string" && hasPlace(ref);
  const title = known ? t.placeIn(placeName(ref, locale), name) : t.title(name);
  return { title, description: known ? t.placeLead(title) : t.lead(name), ...sharePicture(city, locale, shared[locale].home(name)) };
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
