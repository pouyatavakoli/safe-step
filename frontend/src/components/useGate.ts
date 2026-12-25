"use client";

import { usePathname, useRouter } from "next/navigation";
import { loginPath } from "@/lib/access";
import { useFormat, useMessages } from "@/lib/i18n/client";
import { useSession } from "@/lib/session";
import { shared } from "./messages";
import { useToast } from "./Toast";

/** Runs an action that needs an account. Guests go to login and come back; banned users hear why they cannot. */
export function useGate() {
  const me = useSession();
  const t = useMessages(shared);
  const format = useFormat();
  const router = useRouter();
  const path = usePathname();
  const toast = useToast();
  return (run: () => void) => {
    // A saved page does not know who is logged in, and nothing could be sent.
    if (!navigator.onLine) return toast(t.needsConnection);
    if (!me) return router.push(loginPath(path + window.location.search));
    if (me.ban) return toast(me.ban.ends_at ? t.bannedUntil(format.date(me.ban.ends_at)) : t.banned);
    run();
  };
}
