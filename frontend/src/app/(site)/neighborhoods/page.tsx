import type { Metadata } from "next";
import { PlaceList } from "@/features/neighborhoods/PlaceList";
import { listMessages } from "@/features/neighborhoods/listMessages";
import { cityName } from "@/features/cities/cities";
import { getCity } from "@/features/cities/server";
import { getLocale } from "@/lib/i18n/server";

export async function generateMetadata(): Promise<Metadata> {
  const locale = await getLocale();
  const { title, lead } = listMessages[locale];
  return { title, description: lead(cityName(await getCity(), locale)) };
}

export default async function NeighborhoodsPage() {
  return <PlaceList first={await getCity()} />;
}
