"use client";

import { LockClosedIcon } from "@heroicons/react/24/outline";
import { Badge } from "@/components/Badge";
import { useMessages } from "@/lib/i18n/client";
import type { PlaceStatus } from "@/lib/types";
import { placeAdminMessages } from "./placeMessages";

export function StatusBadge({ status }: { status: PlaceStatus }) {
  const t = useMessages(placeAdminMessages);
  return (
    <Badge tone={status === "open" ? "ok" : "plain"}>
      {status === "locked" && <LockClosedIcon className="size-3.5" />}
      {t.status[status]}
    </Badge>
  );
}
