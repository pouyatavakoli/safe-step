import type { Metadata } from "next";
import { InfoPage } from "@/features/info/InfoPage";
import { infoMessages } from "@/features/info/messages";
import { getLocale } from "@/lib/i18n/server";

export async function generateMetadata(): Promise<Metadata> {
  const { title, lead } = infoMessages[await getLocale()].terms;
  return { title, description: lead };
}

export default async function TermsPage() {
  return <InfoPage {...infoMessages[await getLocale()].terms} />;
}
