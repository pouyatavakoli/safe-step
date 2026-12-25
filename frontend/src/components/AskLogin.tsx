"use client";

import { usePathname, useSearchParams } from "next/navigation";
import { createContext, useCallback, useContext, useState, type ReactNode } from "react";
import { loginPath, registerPath } from "@/lib/access";
import { useMessages } from "@/lib/i18n/client";
import { Button, ButtonLink } from "./Button";
import { Dialog } from "./Dialog";
import { EmptyState } from "./EmptyState";
import { shared } from "./messages";

const AskContext = createContext<(next: string) => void>(() => {});

/** Asks guests before they leave for the login page. */
export function AskLoginProvider({ children }: { children: ReactNode }) {
  const t = useMessages(shared);
  const [next, setNext] = useState<string | null>(null);
  const ask = useCallback((path: string) => setNext(path), []);
  const close = () => setNext(null);
  return (
    <AskContext value={ask}>
      {children}
      {next !== null && (
        <Dialog title={t.askLogin} onClose={close}>
          <p>{t.askLoginLead}</p>
          <div className="mt-5 flex flex-wrap gap-2">
            <ButtonLink href={loginPath(next)} onClick={close}>
              {t.login}
            </ButtonLink>
            <ButtonLink href={registerPath(next)} variant="plain" onClick={close}>
              {t.register}
            </ButtonLink>
            <Button variant="plain" onClick={close}>
              {t.notNow}
            </Button>
          </div>
        </Dialog>
      )}
    </AskContext>
  );
}

/** Opens the question. `next` is where people land after they logged in. */
export const useAskLogin = () => useContext(AskContext);

/** Stands in for a page that needs an account, at the same address. */
export function LoginNeeded() {
  const t = useMessages(shared);
  const query = useSearchParams().toString();
  const next = usePathname() + (query && `?${query}`);
  return (
    <main id="main" className="page">
      <h1 className="sr-only">{t.loginNeeded}</h1>
      <EmptyState title={t.loginNeeded}>
        <p>{t.loginNeededLead}</p>
        <div className="flex flex-wrap justify-center gap-2">
          <ButtonLink href={loginPath(next)}>{t.login}</ButtonLink>
          <ButtonLink href={registerPath(next)} variant="plain">
            {t.register}
          </ButtonLink>
        </div>
      </EmptyState>
    </main>
  );
}
