import { ButtonLink } from "@/components/Button";
import { EmptyState } from "@/components/EmptyState";
import type { Locale } from "@/lib/i18n";
import { aboutMessages } from "./aboutMessages";

/** What stands on a page that does not exist. */
export function Lost({ locale }: { locale: Locale }) {
  const t = aboutMessages[locale];
  return (
    <main id="main" className="page">
      <h1 className="sr-only">{t.notFound}</h1>
      <EmptyState title={t.notFound}>
        <p>{t.notFoundLead}</p>
        <ButtonLink href="/">{t.home}</ButtonLink>
      </EmptyState>
    </main>
  );
}
