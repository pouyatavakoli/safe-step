"use client";

import { usePathname } from "next/navigation";
import { useFormat, useMessages } from "@/lib/i18n/client";
import { useSession } from "@/lib/session";
import { useAskLogin } from "./AskLogin";
import { shared } from "./messages";
import { useToast } from "./Toast";

/** Runs an action that needs an account. Guests are asked to log in, and come back afterwards; banned users hear why they cannot. */
export function useGate() {
  const me = useSession();
  const t = useMessages(shared);
  const format = useFormat();
  const askLogin = useAskLogin();
  const path = usePathname();
  const toast = useToast();
  return (run: () => void) => {
    // A saved page does not know who is logged in, and nothing could be sent.
    if (!navigator.onLine) return toast(t.needsConnection);
    if (!me) return askLogin(path + window.location.search);
    if (me.ban) return toast(me.ban.ends_at ? t.bannedUntil(format.date(me.ban.ends_at)) : t.banned);
    run();
  };
}
