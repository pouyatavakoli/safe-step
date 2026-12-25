"use client";

import { useEffect } from "react";
import { loginPath } from "@/lib/access";
import { ApiError } from "@/lib/api";
import { useMessages } from "@/lib/i18n/client";
import { Button } from "./Button";
import { FormError } from "./FormError";
import { Niloofar } from "./Niloofar";
import { shared } from "./messages";
import { useErrorText } from "./useErrorText";

/** Something is on its way. `fill` centres it in a box that already has a height. */
export function Loading({ fill = false }: { fill?: boolean }) {
  const t = useMessages(shared);
  return (
    <div role="status" className={`grid place-items-center ${fill ? "h-full" : "py-8"}`}>
      <Niloofar />
      <span className="sr-only">{t.loading}</span>
    </div>
  );
}

/** Shown when a part of the page could not be read. Sends people whose session has ended to login. */
export function LoadError({ error, retry }: { error: unknown; retry: () => void }) {
  const t = useMessages(shared);
  const text = useErrorText();
  const signedOut = error instanceof ApiError && error.code === "unauthenticated";
  useEffect(() => {
    if (signedOut) window.location.replace(loginPath(window.location.pathname + window.location.search));
  }, [signedOut]);
  return (
    <div className="flex flex-col items-start gap-3 py-4">
      <FormError>{text(error)}</FormError>
      <Button variant="plain" onClick={retry}>
        {t.retry}
      </Button>
    </div>
  );
}
