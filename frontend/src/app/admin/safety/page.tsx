import type { Metadata } from "next";
import { AspectsAdmin } from "@/features/admin/AspectsAdmin";
import { teamMessages } from "@/features/admin/teamMessages";
import { getLocale } from "@/lib/i18n/server";

export async function generateMetadata(): Promise<Metadata> {
  return { title: teamMessages[await getLocale()].safety };
}

export default function AspectsPage() {
  return <AspectsAdmin />;
}
