import type { Metadata } from "next";
import { InfoPage } from "@/features/info/InfoPage";
import { infoMessages } from "@/features/info/messages";
import { getLocale } from "@/lib/i18n/server";

export async function generateMetadata(): Promise<Metadata> {
  const { title, lead } = infoMessages[await getLocale()].privacy;
  return { title, description: lead };
}

export default async function PrivacyPage() {
  return <InfoPage {...infoMessages[await getLocale()].privacy} />;
}
