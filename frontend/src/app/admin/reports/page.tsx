import type { Metadata } from "next";
import { Reports } from "@/features/admin/Reports";
import { moderationMessages } from "@/features/admin/moderationMessages";
import { getLocale } from "@/lib/i18n/server";

export async function generateMetadata(): Promise<Metadata> {
  return { title: moderationMessages[await getLocale()].reports };
}

export default function ReportsPage() {
  return <Reports />;
}
