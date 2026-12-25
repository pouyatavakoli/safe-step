import type { Metadata } from "next";
import { LoginNeeded } from "@/components/AskLogin";
import { shared } from "@/components/messages";
import { Security } from "@/features/account/Security";
import { SettingsForm } from "@/features/account/SettingsForm";
import { SavedMaps } from "@/features/pwa/SavedMaps";
import { getMe } from "@/lib/auth";
import { getLocale } from "@/lib/i18n/server";

export async function generateMetadata(): Promise<Metadata> {
  return { title: shared[await getLocale()].settings };
}

export default async function SettingsPage() {
  const me = await getMe();
  if (!me) return <LoginNeeded />;
  return (
    <main id="main" className="page">
      <SettingsForm me={me} />
      <SavedMaps className="mt-6 max-w-xl" />
      <Security me={me} />
    </main>
  );
}
