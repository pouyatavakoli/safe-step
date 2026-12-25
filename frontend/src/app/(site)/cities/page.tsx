import type { Metadata } from "next";
import { CityList } from "@/features/cities/CityList";
import { cityMessages } from "@/features/cities/messages";
import { InstallCard } from "@/features/pwa/InstallCard";
import { SavedMaps } from "@/features/pwa/SavedMaps";
import { getLocale } from "@/lib/i18n/server";

export async function generateMetadata(): Promise<Metadata> {
  const { title, lead } = cityMessages[await getLocale()];
  return { title, description: lead };
}

export default async function CitiesPage() {
  const t = cityMessages[await getLocale()];
  return (
    <main id="main" className="page">
      <h1 className="text-3xl">{t.title}</h1>
      <p className="mt-1 text-muted">{t.lead}</p>
      <InstallCard className="mt-5" />
      <CityList />
      <SavedMaps className="mt-6" />
    </main>
  );
}
