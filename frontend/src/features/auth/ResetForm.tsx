"use client";

import { useRouter } from "next/navigation";
import { useState } from "react";
import { Button, ButtonLink } from "@/components/Button";
import { TextField } from "@/components/Field";
import { FormError } from "@/components/FormError";
import { useToast } from "@/components/Toast";
import { useErrorText } from "@/components/useErrorText";
import { api, ApiError } from "@/lib/api";
import { useMessages } from "@/lib/i18n/client";
import { useSubmit } from "@/lib/useSubmit";
import { authMessages } from "./messages";
import { isPassword } from "./rules";
import { useLinkToken } from "./useLinkToken";

export function ResetForm({ token: fromLink }: { token: string }) {
  const t = useMessages(authMessages);
  const errorText = useErrorText();
  const toast = useToast();
  const router = useRouter();
  const token = useLinkToken(fromLink);
  const [password, setPassword] = useState("");
  const [checked, setChecked] = useState(false);
  const { busy, error, submit } = useSubmit(async () => {
    setChecked(true);
    if (!isPassword(password)) return;
    await api.post("/auth/password/reset", { token, password });
    toast(t.resetDone);
    router.push("/login");
    router.refresh();
  });
  // The password already passed the same limits here, so the API can only be refusing the link.
  const badLink = !token || (error instanceof ApiError && error.code === "invalid");

  return (
    <form onSubmit={submit} noValidate className="grid gap-5">
      <h1 className="text-3xl">{t.resetTitle}</h1>
      {badLink ? (
        <>
          <FormError>{t.badLink}</FormError>
          <ButtonLink href="/forgot-password">{t.newLink}</ButtonLink>
        </>
      ) : (
        <>
          {Boolean(error) && <FormError>{errorText(error)}</FormError>}
          <TextField
            label={t.newPassword}
            type="password"
            name="password"
            autoComplete="new-password"
            dir="ltr"
            value={password}
            onChange={(event) => setPassword(event.target.value)}
            hint={t.passwordHint}
            error={checked && !isPassword(password) && t.passwordError}
          />
          <Button type="submit" disabled={busy}>
            {t.resetSave}
          </Button>
        </>
      )}
    </form>
  );
}
