"use client";

import { useRouter } from "next/navigation";
import { useState } from "react";
import { Button, ButtonLink } from "@/components/Button";
import { FormError } from "@/components/FormError";
import { shared } from "@/components/messages";
import { useErrorText } from "@/components/useErrorText";
import { api, ApiError } from "@/lib/api";
import { useMessages } from "@/lib/i18n/client";
import { useSession } from "@/lib/session";
import { useSubmit } from "@/lib/useSubmit";
import { EmailLinkForm } from "./EmailLinkForm";
import { authMessages } from "./messages";
import { useLinkToken } from "./useLinkToken";

/** Waits for a button press, because a link preview could otherwise use the token up. */
export function VerifyForm({ token: fromLink }: { token: string }) {
  const t = useMessages(authMessages);
  const s = useMessages(shared);
  const me = useSession();
  const errorText = useErrorText();
  const router = useRouter();
  const token = useLinkToken(fromLink);
  const [done, setDone] = useState(false);
  const { busy, error, submit } = useSubmit(async () => {
    await api.post("/auth/email/verify", { token });
    setDone(true);
    router.refresh();
  });
  const badLink = !token || (error instanceof ApiError && error.code === "invalid");

  return (
    <div className="grid gap-5">
      <h1 className="text-3xl">{t.verifyTitle}</h1>
      {done ? (
        <>
          <p role="status" className="rounded-lg bg-ok-soft px-4 py-3 text-ok">
            {t.verified}
          </p>
          <div className="flex flex-wrap gap-2">
            {/* Most people open the link on a device where they are not logged in. */}
            {me ? <ButtonLink href="/account">{s.account}</ButtonLink> : <ButtonLink href="/login">{t.login}</ButtonLink>}
            <ButtonLink href="/" variant="plain">
              {t.toMap}
            </ButtonLink>
          </div>
        </>
      ) : badLink ? (
        <>
          <FormError>{t.badLink}</FormError>
          <EmailLinkForm kind="email/resend" />
        </>
      ) : (
        <>
          <p>{t.verifyLead}</p>
          {Boolean(error) && <FormError>{errorText(error)}</FormError>}
          <Button disabled={busy} onClick={() => submit()}>
            {t.verify}
          </Button>
        </>
      )}
    </div>
  );
}
