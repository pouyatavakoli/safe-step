import type { Metadata } from "next";
import { Logo } from "@/components/Logo";
import { Offline } from "@/features/pwa/Offline";
import { pwaMessages } from "@/features/pwa/messages";
import { getLocale } from "@/lib/i18n/server";

export async function generateMetadata(): Promise<Metadata> {
  return { title: pwaMessages[await getLocale()].offline, robots: { index: false } };
}

/** The service worker keeps a copy of this page and shows it when there is no connection. */
export default async function OfflinePage() {
  const t = pwaMessages[await getLocale()];
  return (
    <>
      <header className="flex min-h-16 items-center border-b border-line bg-paper px-4">
        <Logo />
      </header>
      <main id="main" className="page">
        <h1 className="text-center text-3xl">{t.offline}</h1>
        <Offline />
      </main>
    </>
  );
}
