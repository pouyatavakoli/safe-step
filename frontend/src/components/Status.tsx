"use client";

import { loginPath } from "@/lib/access";
import { ApiError } from "@/lib/api";
import { useMessages } from "@/lib/i18n/client";
import { Button } from "./Button";
import { FormError } from "./FormError";
import { Rosette } from "./Rosette";
import { shared } from "./messages";
import { useErrorText } from "./useErrorText";

/** Something is on its way. `fill` centres it in a box that already has a height. */
export function Loading({ fill = false }: { fill?: boolean }) {
  const t = useMessages(shared);
  return (
    <div role="status" className={`grid place-items-center ${fill ? "h-full" : "py-8"}`}>
      <Rosette />
      <span className="sr-only">{t.loading}</span>
    </div>
  );
}

/** Shown when a part of the page could not be read. People whose session has ended can log in again. */
export function LoadError({ error, retry }: { error: unknown; retry: () => void }) {
  const t = useMessages(shared);
  const text = useErrorText();
  if (error instanceof ApiError && error.code === "unauthenticated")
    return (
      <div className="flex flex-col items-start gap-3 py-4">
        <FormError>{t.loggedOut}</FormError>
        {/* A full load, because everything on this page still belongs to the old session. */}
        <Button onClick={() => window.location.assign(loginPath(window.location.pathname + window.location.search))}>{t.login}</Button>
      </div>
    );
  return (
    <div className="flex flex-col items-start gap-3 py-4">
      <FormError>{text(error)}</FormError>
      <Button variant="plain" onClick={retry}>
        {t.retry}
      </Button>
    </div>
  );
}
