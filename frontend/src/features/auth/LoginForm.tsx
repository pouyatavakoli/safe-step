"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { useState } from "react";
import { Button } from "@/components/Button";
import { TextField } from "@/components/Field";
import { FormError } from "@/components/FormError";
import { useErrorText } from "@/components/useErrorText";
import { api, ApiError } from "@/lib/api";
import { useMessages } from "@/lib/i18n/client";
import { useSubmit } from "@/lib/useSubmit";
import { authMessages } from "./messages";
import { ResendButton } from "./ResendButton";
import { isEmail } from "./rules";

export function LoginForm({ next }: { next: string }) {
  const t = useMessages(authMessages);
  const errorText = useErrorText();
  const router = useRouter();
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [stay, setStay] = useState(false);
  const [checked, setChecked] = useState(false);
  const valid = isEmail(email) && password !== "";

  const { busy, error, submit } = useSubmit(async () => {
    setChecked(true);
    if (!valid) return;
    await api.post("/auth/login", { email: email.trim(), password, stay_signed_in: stay });
    router.push(next);
    router.refresh();
  });
  const code = error instanceof ApiError ? error.code : null;

  return (
    <form onSubmit={submit} noValidate className="grid gap-5">
      <h1 className="text-3xl">{t.login}</h1>
      {code === "email_not_verified" ? (
        <>
          <FormError>{t.unverifiedLogin}</FormError>
          <ResendButton email={email.trim()} />
        </>
      ) : (
        Boolean(error) && <FormError>{code === "unauthenticated" ? t.wrong : errorText(error)}</FormError>
      )}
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
      <TextField
        label={t.password}
        type="password"
        name="password"
        autoComplete="current-password"
        dir="ltr"
        value={password}
        onChange={(event) => setPassword(event.target.value)}
        error={checked && !password && t.passwordMissing}
      />
      <label className="flex min-h-11 items-center gap-3">
        <input type="checkbox" className="size-5 accent-teal" checked={stay} onChange={(event) => setStay(event.target.checked)} />
        {t.stay}
      </label>
      <Button type="submit" disabled={busy}>
        {t.login}
      </Button>
      <p className="flex flex-wrap justify-between gap-3">
        <Link href="/forgot-password" className="link">
          {t.forgot}
        </Link>
        <span>
          {t.newHere}{" "}
          <Link href={next === "/" ? "/register" : `/register?next=${encodeURIComponent(next)}`} className="link">
            {t.register}
          </Link>
        </span>
      </p>
    </form>
  );
}
