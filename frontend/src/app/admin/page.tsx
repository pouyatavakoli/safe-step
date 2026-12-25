import type { Metadata } from "next";
import { Overview } from "@/features/admin/Overview";
import { adminMessages } from "@/features/admin/messages";
import { getLocale } from "@/lib/i18n/server";

export async function generateMetadata(): Promise<Metadata> {
  return { title: adminMessages[await getLocale()].overview };
}

export default function AdminHome() {
  return <Overview />;
}
