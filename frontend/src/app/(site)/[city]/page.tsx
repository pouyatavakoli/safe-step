import type { Metadata } from "next";
import { notFound } from "next/navigation";
import { Suspense } from "react";
import { shared } from "@/components/messages";
import { sharePicture } from "@/lib/share";
import { cityName, hasMap, hasPlace, placeName } from "@/features/cities/cities";
import { Loading } from "@/components/Status";
import { careMessages } from "@/features/cats/careMessages";
import { MapView } from "@/features/map/MapView";
import { mapMessages } from "@/features/map/messages";
import { getLocale } from "@/lib/i18n/server";
import { readApi } from "@/lib/serverApi";
import type { Cat } from "@/lib/types";

/** The city in the address, or the "not found" page. */
async function cityOf({ params }: PageProps<"/[city]">) {
  const { city } = await params;
  if (!hasMap(city)) notFound();
  return city;
}

/** The cat in the address, or nothing when it does not live on this map now. */
async function catOf(city: string, id: string | string[] | undefined) {
  if (typeof id !== "string" || !/^\d{1,15}$/.test(id)) return undefined;
  const cats = await readApi<Cat[]>(`/cities/${city}/cats`);
  return cats?.find((cat) => String(cat.id) === id);
}

export async function generateMetadata(props: PageProps<"/[city]">): Promise<Metadata> {
  const [city, locale] = [await cityOf(props), await getLocale()];
  const { place, cat: catId } = await props.searchParams;
  const t = mapMessages[locale];
  const name = cityName(city, locale);
  const picture = sharePicture(city, locale, shared[locale].home(name));
  const cat = await catOf(city, catId);
  if (cat) {
    const care = careMessages[locale];
    return { title: care.shareCat(cat.name, placeName(cat, locale)), description: care.shareCatLead(cat.name, name), ...picture };
  }
  const ref = { city_slug: city, neighborhood_slug: String(place) };
  const known = typeof place === "string" && hasPlace(ref);
  const title = known ? t.placeIn(placeName(ref, locale), name) : t.title(name);
  return { title, description: known ? t.placeLead(title) : t.lead(name), ...picture };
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
