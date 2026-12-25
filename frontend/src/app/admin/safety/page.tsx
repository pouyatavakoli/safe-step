import type { Metadata } from "next";
import { SafetyChoices } from "@/features/admin/SafetyChoices";
import { teamMessages } from "@/features/admin/teamMessages";
import { getLocale } from "@/lib/i18n/server";

export async function generateMetadata(): Promise<Metadata> {
  return { title: teamMessages[await getLocale()].safety };
}

export default function SafetyChoicesPage() {
  return <SafetyChoices />;
}
