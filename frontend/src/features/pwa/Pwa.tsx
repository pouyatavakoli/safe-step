"use client";

import { useEffect, useState } from "react";
import { Button } from "@/components/Button";
import { CloseButton } from "@/components/CloseButton";
import { Dialog } from "@/components/Dialog";
import { useToast } from "@/components/Toast";
import { useLocale, useMessages } from "@/lib/i18n/client";
import { hideSteps, useInstall, watchInstall } from "./install";
import { pwaMessages } from "./messages";
import { startWorker, tellWorker } from "./worker";

/** Starts the service worker, and tells when a new version is ready. */
export function Pwa() {
  const t = useMessages(pwaMessages);
  const toast = useToast();
  const locale = useLocale();
  const { showsSteps } = useInstall();
  const [update, setUpdate] = useState<(() => void) | null>(null);

  useEffect(() => watchInstall(() => toast(t.installed)), [toast, t]);
  useEffect(() => startWorker((use) => setUpdate(() => use)), []);
  useEffect(() => void tellWorker("language", locale), [locale]);

  return (
    <>
      {update && (
        <div role="status" className="fixed inset-x-4 bottom-[calc(var(--bar)+24px)] z-50 mx-auto flex max-w-md flex-wrap items-center gap-2 rounded-xl border border-teal bg-paper p-2 ps-4 shadow-lg">
          <span className="min-w-0 flex-1 basis-40 py-1 font-semibold">{t.newVersion}</span>
          <Button size="sm" onClick={update}>
            {t.reload}
          </Button>
          <CloseButton onClick={() => setUpdate(null)} />
        </div>
      )}
      {showsSteps && (
        <Dialog title={t.iosTitle} onClose={hideSteps}>
          <ol className="grid gap-3">
            {t.iosSteps.map((step, i) => (
              <li key={step} className="flex gap-3">
                <Step number={i + 1} />
                <span className="pt-0.5">{step}</span>
              </li>
            ))}
          </ol>
        </Dialog>
      )}
    </>
  );
}

function Step({ number }: { number: number }) {
  const shown = new Intl.NumberFormat(useLocale() === "fa" ? "fa-IR" : "en-GB").format(number);
  return (
    <span aria-hidden className="grid size-7 shrink-0 place-items-center rounded-full bg-teal font-semibold text-white">
      {shown}
    </span>
  );
}
