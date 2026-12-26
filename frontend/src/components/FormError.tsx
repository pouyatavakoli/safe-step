"use client";

import { useRouter } from "next/navigation";
import { useEffect, type ReactNode } from "react";
import { api } from "@/lib/api";
import { useMessages } from "@/lib/i18n/client";
import { shared } from "./messages";

/** A problem with a whole form or page. It is read out when it appears. */
export function FormError({ children }: { children?: ReactNode }) {
  const t = useMessages(shared);
  if (!children) return null;
  return (
    <div role="alert" className="rounded-lg bg-accent-soft px-4 py-3 text-[15px] text-accent-deep">
      {/* Every form passes what useErrorText says, so all of them are covered here. The login form has its own words for this error. */}
      {children === t.errors.unauthenticated ? <LoginEnded /> : children}
    </div>
  );
}

/** Offers login in another tab, so that the form and its text stay open in this one. */
function LoginEnded() {
  const t = useMessages(shared);
  const router = useRouter();

  useEffect(() => {
    const back = () => {
      if (document.visibilityState !== "visible") return;
      // Only when somebody has logged in. For a guest the server would replace the page, and the text with it.
      api.get("/me").then(
        () => router.refresh(),
        () => {},
      );
    };
    document.addEventListener("visibilitychange", back);
    return () => document.removeEventListener("visibilitychange", back);
  }, [router]);

  return (
    <>
      {t.loginEnded}{" "}
      <a href="/login" target="_blank" rel="noopener" className="font-semibold underline">
        {t.loginNewTab}
      </a>
    </>
  );
}
