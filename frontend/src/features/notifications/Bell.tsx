"use client";

import { BellIcon } from "@heroicons/react/24/outline";
import Link from "next/link";
import { useFormat, useMessages } from "@/lib/i18n/client";
import { useSession } from "@/lib/session";
import { notificationMessages } from "./messages";

/** The bell in the header, with the number of unread notifications. */
export function Bell() {
  const t = useMessages(notificationMessages);
  const format = useFormat();
  const count = useSession()?.unread_count;
  if (count === undefined) return null;
  return (
    <Link href="/notifications" aria-label={t.bell(count, format.number(count))} className="relative grid size-11 shrink-0 place-items-center rounded-lg hover:bg-wash">
      <BellIcon className="size-6" />
      {count > 0 && (
        <span aria-hidden="true" className="absolute end-0.5 top-0.5 grid h-5 min-w-5 place-items-center rounded-full bg-accent px-1 text-xs font-bold text-white">
          {format.number(Math.min(count, 99))}
        </span>
      )}
    </Link>
  );
}
