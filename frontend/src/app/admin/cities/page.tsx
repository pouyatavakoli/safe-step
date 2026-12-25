import type { Metadata } from "next";
import { Cities } from "@/features/admin/Cities";
import { placeAdminMessages } from "@/features/admin/placeMessages";
import { getLocale } from "@/lib/i18n/server";

export async function generateMetadata(): Promise<Metadata> {
  return { title: placeAdminMessages[await getLocale()].cities };
}

export default function CitiesPage() {
  return <Cities />;
}
