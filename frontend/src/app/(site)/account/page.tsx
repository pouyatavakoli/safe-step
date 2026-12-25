import type { Metadata } from "next";
import { shared } from "@/components/messages";
import { Dashboard } from "@/features/account/Dashboard";
import { requireUser } from "@/lib/auth";
import { getLocale } from "@/lib/i18n/server";

export async function generateMetadata(): Promise<Metadata> {
  return { title: shared[await getLocale()].account };
}

export default async function AccountPage({ searchParams }: PageProps<"/account">) {
  const { tab } = await searchParams;
  const me = await requireUser(tab === "cats" ? "/account?tab=cats" : "/account");
  return <Dashboard me={me} first={typeof tab === "string" ? tab : undefined} />;
}
