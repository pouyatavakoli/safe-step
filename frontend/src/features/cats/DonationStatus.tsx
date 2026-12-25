"use client";

import { Badge } from "@/components/Badge";
import { useMessages } from "@/lib/i18n/client";
import { donationMessages } from "./donationMessages";

const tones = { pending: "warn", paid: "ok", cancelled: "plain", failed: "bad", deleted: "bad" } as const;

export function DonationStatus({ status }: { status: keyof typeof tones }) {
  const t = useMessages(donationMessages);
  return <Badge tone={tones[status]}>{t.statuses[status]}</Badge>;
}
