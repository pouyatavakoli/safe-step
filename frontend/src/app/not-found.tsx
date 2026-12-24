import type { Metadata } from "next";
import { ButtonLink } from "@/components/Button";
import { EmptyState } from "@/components/EmptyState";
import { SiteHeader } from "@/components/SiteHeader";
import { aboutMessages } from "@/features/info/aboutMessages";
import { getLocale } from "@/lib/i18n/server";

export async function generateMetadata(): Promise<Metadata> {
  return { title: aboutMessages[await getLocale()].notFound };
}

export default async function NotFound() {
  const t = aboutMessages[await getLocale()];
  return (
    <>
      <SiteHeader />
      <main id="main" className="page">
        <h1 className="sr-only">{t.notFound}</h1>
        <EmptyState title={t.notFound}>
          <p>{t.notFoundLead}</p>
          <ButtonLink href="/">{t.home}</ButtonLink>
        </EmptyState>
      </main>
    </>
  );
}
