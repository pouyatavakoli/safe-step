"use client";

import { useState } from "react";
import { Button } from "@/components/Button";
import { TextField } from "@/components/Field";
import { FormError } from "@/components/FormError";
import { useErrorText } from "@/components/useErrorText";
import { api } from "@/lib/api";
import { useMessages } from "@/lib/i18n/client";
import { useSubmit } from "@/lib/useSubmit";
import { authMessages } from "./messages";
import { isEmail } from "./rules";

/** Asks for an email address and sends a link to it. The answer never says whether the account exists. */
export function EmailLinkForm({ kind }: { kind: "password/forgot" | "email/resend" }) {
  const t = useMessages(authMessages);
  const errorText = useErrorText();
  const [email, setEmail] = useState("");
  const [checked, setChecked] = useState(false);
  const [sent, setSent] = useState(false);
  const { busy, error, submit } = useSubmit(async () => {
    setChecked(true);
    if (!isEmail(email)) return;
    await api.post(`/auth/${kind}`, { email: email.trim() });
    setSent(true);
  });

  if (sent)
    return (
      <p role="status" className="rounded-lg bg-ok-soft px-4 py-3 text-ok">
        {t.linkSent}
      </p>
    );
  return (
    <form onSubmit={submit} noValidate className="grid gap-5">
      {Boolean(error) && <FormError>{errorText(error)}</FormError>}
      <TextField
        label={t.email}
        type="email"
        name="email"
        autoComplete="email"
        dir="ltr"
        value={email}
        onChange={(event) => setEmail(event.target.value)}
        error={checked && !isEmail(email) && t.emailError}
      />
      <Button type="submit" disabled={busy}>
        {t.sendLink}
      </Button>
    </form>
  );
}
