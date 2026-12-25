import type { Metadata } from "next";
import { LoginNeeded } from "@/components/AskLogin";
import { shared } from "@/components/messages";
import { Dashboard } from "@/features/account/Dashboard";
import { getMe } from "@/lib/auth";
import { getLocale } from "@/lib/i18n/server";

export async function generateMetadata(): Promise<Metadata> {
  return { title: shared[await getLocale()].account };
}

export default async function AccountPage({ searchParams }: PageProps<"/account">) {
  const { tab } = await searchParams;
  const me = await getMe();
  if (!me) return <LoginNeeded />;
  return <Dashboard me={me} first={typeof tab === "string" ? tab : undefined} />;
}
