"use client";

import { Button, ButtonLink } from "@/components/Button";
import { EmptyState } from "@/components/EmptyState";
import { shared } from "@/components/messages";
import { aboutMessages } from "@/features/info/aboutMessages";
import { useMessages } from "@/lib/i18n/client";

export default function ErrorPage({ reset }: { reset: () => void }) {
  const t = useMessages(aboutMessages);
  const s = useMessages(shared);
  return (
    <main id="main" className="page">
      <h1 className="sr-only">{t.failed}</h1>
      <EmptyState title={t.failed}>
        <p>{t.failedLead}</p>
        <div className="flex flex-wrap justify-center gap-2">
          <Button onClick={reset}>{s.retry}</Button>
          <ButtonLink href="/" variant="plain">
            {t.home}
          </ButtonLink>
        </div>
      </EmptyState>
    </main>
  );
}
