import type { Metadata } from "next";
import { cookies } from "next/headers";
import { notFound, redirect } from "next/navigation";
import { Suspense } from "react";
import { shared } from "@/components/messages";
import { sharePicture } from "@/lib/share";
import { cityCookie, cityName, cityPath, firstCity, hasMap, hasPlace, isCitySlug, placeName } from "@/features/cities/cities";
import { Loading } from "@/components/Status";
import { careMessages } from "@/features/cats/careMessages";
import { MapView } from "@/features/map/MapView";
import { mapMessages } from "@/features/map/messages";
import { getLocale } from "@/lib/i18n/server";
import { readApi } from "@/lib/serverApi";
import type { Cat, City, MapArea } from "@/lib/types";

/** The city in the address, or the "not found" page. The API knows the cities that an admin added. */
async function cityOf({ params }: PageProps<"/[city]">): Promise<{ slug: string; /** As the API stores it. */ name?: string }> {
  const { city: slug } = await params;
  if (hasMap(slug)) return { slug };
  if (!isCitySlug(slug)) notFound();
  const cities = await readApi<City[]>("/cities");
  const city = cities?.find((one) => one.slug === slug);
  // Without an answer, the map itself says what is wrong.
  if (city || !cities) return { slug, name: city?.name };
  // The start page opens the last city. When that one is gone, it must not be a dead end.
  if ((await cookies()).get(cityCookie)?.value === slug) redirect(cityPath(firstCity));
  notFound();
}

/** The neighbourhood in the address with its name, or nothing when this city does not have it. */
async function placeOf(city: string, slug: string | string[] | undefined) {
  if (typeof slug !== "string") return undefined;
  const ref = { city_slug: city, neighborhood_slug: slug };
  if (hasMap(city)) return hasPlace(ref) ? ref : undefined;
  const area = (await readApi<MapArea[]>(`/cities/${city}/map`))?.find((one) => one.slug === slug);
  return area && { ...ref, neighborhood_name: area.name };
}

/** The cat in the address, or nothing when it does not live on this map now. */
async function catOf(city: string, id: string | string[] | undefined) {
  if (typeof id !== "string" || !/^\d{1,15}$/.test(id)) return undefined;
  const cats = await readApi<Cat[]>(`/cities/${city}/cats`);
  return cats?.find((cat) => String(cat.id) === id);
}

export async function generateMetadata(props: PageProps<"/[city]">): Promise<Metadata> {
  const [{ slug: city, name: stored }, locale] = [await cityOf(props), await getLocale()];
  const { place, cat: catId } = await props.searchParams;
  const t = mapMessages[locale];
  const name = cityName(city, locale, stored);
  // Only a drawn map has a picture of its own. The others keep the one of the site.
  const picture = hasMap(city) ? sharePicture(city, locale, shared[locale].home(name)) : {};
  const cat = await catOf(city, catId);
  if (cat) {
    const care = careMessages[locale];
    return { title: care.shareCat(cat.name, placeName(cat, locale)), description: care.shareCatLead(cat.name, name), ...picture };
  }
  const known = await placeOf(city, place);
  const title = known ? t.placeIn(placeName(known, locale), name) : t.title(name);
  return { title, description: known ? t.placeLead(title) : t.lead(name), ...picture };
}

export default async function CityPage(props: PageProps<"/[city]">) {
  const [{ slug: city, name }, locale] = [await cityOf(props), await getLocale()];
  return (
    <main id="main" className="full-map relative h-[calc(100dvh-var(--head)-var(--bar))] overflow-hidden">
      <h1 className="sr-only">{mapMessages[locale].title(cityName(city, locale, name))}</h1>
      <Suspense fallback={<Loading fill />}>
        <MapView key={city} city={city} name={name} />
      </Suspense>
    </main>
  );
}
