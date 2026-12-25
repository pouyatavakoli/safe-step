"use client";

import { ArrowDownOnSquareIcon } from "@heroicons/react/24/outline";
import { Button } from "@/components/Button";
import { CloseButton } from "@/components/CloseButton";
import { menuItem } from "@/components/Menu";
import { useMessages } from "@/lib/i18n/client";
import { closeInvitation, install, useInstall } from "./install";
import { pwaMessages } from "./messages";

/** Invites people to install the site, in browsers that can. */
export function InstallCard({ className = "" }: { className?: string }) {
  const t = useMessages(pwaMessages);
  const { way, closed } = useInstall();
  if (!way || closed) return null;
  return (
    <section aria-label={t.install} className={`card flex items-start gap-4 ${className}`}>
      {/* eslint-disable-next-line @next/next/no-img-element -- a small icon that is already the right size */}
      <img src="/icon-192.png" alt="" width={56} height={56} className="rounded-xl" />
      <div className="min-w-0 flex-1">
        <h2 className="text-lg">{t.install}</h2>
        <p className="text-muted">{t.installLead}</p>
        <Button className="mt-3" onClick={() => void install()}>
          <ArrowDownOnSquareIcon className="size-5" />
          {t.install}
        </Button>
      </div>
      <CloseButton onClick={closeInvitation} className="-me-2 -mt-2" />
    </section>
  );
}

/** The same in the menu, where it stays. */
export function InstallItem() {
  const t = useMessages(pwaMessages);
  const { way } = useInstall();
  if (!way) return null;
  return (
    <button type="button" onClick={() => void install()} className={menuItem}>
      <ArrowDownOnSquareIcon className="size-5" />
      {t.install}
    </button>
  );
}
