import type { Metadata } from "next";
import { PlaceList } from "@/features/neighborhoods/PlaceList";
import { listMessages } from "@/features/neighborhoods/listMessages";
import { getLocale } from "@/lib/i18n/server";

export async function generateMetadata(): Promise<Metadata> {
  const { title, lead } = listMessages[await getLocale()];
  return { title, description: lead };
}

export default function NeighborhoodsPage() {
  return <PlaceList />;
}
