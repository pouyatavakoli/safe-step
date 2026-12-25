import type { Metadata } from "next";
import { Team } from "@/features/admin/Team";
import { teamMessages } from "@/features/admin/teamMessages";
import { getLocale } from "@/lib/i18n/server";

export async function generateMetadata(): Promise<Metadata> {
  return { title: teamMessages[await getLocale()].team };
}

export default function TeamPage() {
  return <Team />;
}
