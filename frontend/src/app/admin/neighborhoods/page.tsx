import type { Metadata } from "next";
import { Neighborhoods } from "@/features/admin/Neighborhoods";
import { placeAdminMessages } from "@/features/admin/placeMessages";
import { getLocale } from "@/lib/i18n/server";

export async function generateMetadata(): Promise<Metadata> {
  return { title: placeAdminMessages[await getLocale()].neighborhoods };
}

export default function NeighborhoodsPage() {
  return <Neighborhoods />;
}
