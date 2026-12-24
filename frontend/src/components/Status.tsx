"use client";

import { useEffect } from "react";
import { loginPath } from "@/lib/access";
import { ApiError } from "@/lib/api";
import { useMessages } from "@/lib/i18n/client";
import { Button } from "./Button";
import { FormError } from "./FormError";
import { shared } from "./messages";
import { useErrorText } from "./useErrorText";

export function Loading() {
  const t = useMessages(shared);
  return (
    <p role="status" className="py-8 text-center text-muted">
      {t.loading}
    </p>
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
