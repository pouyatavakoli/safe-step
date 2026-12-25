"use client";

import { Button } from "@/components/Button";
import { FormError } from "@/components/FormError";
import { useToast } from "@/components/Toast";
import { useErrorText } from "@/components/useErrorText";
import { api } from "@/lib/api";
import { useMessages } from "@/lib/i18n/client";
import { useSubmit } from "@/lib/useSubmit";
import { authMessages } from "./messages";

export function ResendButton({ email }: { email: string }) {
  const t = useMessages(authMessages);
  const toast = useToast();
  const errorText = useErrorText();
  const { busy, error, submit } = useSubmit(async () => {
    await api.post("/auth/email/resend", { email });
    toast(t.linkSent);
  });
  return (
    <>
      {Boolean(error) && <FormError>{errorText(error)}</FormError>}
      <Button variant="plain" disabled={busy} onClick={() => submit()}>
        {t.resend}
      </Button>
    </>
  );
}
