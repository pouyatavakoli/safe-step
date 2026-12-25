import type { Metadata } from "next";
import { ScoreSettings } from "@/features/admin/ScoreSettings";
import { teamMessages } from "@/features/admin/teamMessages";
import { getLocale } from "@/lib/i18n/server";

export async function generateMetadata(): Promise<Metadata> {
  return { title: teamMessages[await getLocale()].settings };
}

export default function ScoreSettingsPage() {
  return <ScoreSettings />;
}
