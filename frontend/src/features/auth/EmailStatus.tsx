"use client";

import { Badge } from "@/components/Badge";
import { useMessages } from "@/lib/i18n/client";
import { useSession } from "@/lib/session";
import { authMessages } from "./messages";
import { ResendButton } from "./ResendButton";

export function EmailStatus() {
  const t = useMessages(authMessages);
  const me = useSession();
  if (!me) return null;
  if (me.is_verified) return <Badge tone="ok">{t.emailVerified}</Badge>;
  return (
    <div className="flex flex-wrap items-center gap-3">
      <Badge tone="warn">{t.emailUnverified}</Badge>
      <ResendButton email={me.email} />
    </div>
  );
}
