import type { Metadata } from "next";
import { shared } from "@/components/messages";
import { Dashboard } from "@/features/account/Dashboard";
import { requireUser } from "@/lib/auth";
import { getLocale } from "@/lib/i18n/server";

export async function generateMetadata(): Promise<Metadata> {
  return { title: shared[await getLocale()].account };
}

export default async function AccountPage() {
  return <Dashboard me={await requireUser("/account")} />;
}
