"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { useState } from "react";
import { Button } from "@/components/Button";
import { TextField } from "@/components/Field";
import { FormError } from "@/components/FormError";
import { useToast } from "@/components/Toast";
import { useErrorText } from "@/components/useErrorText";
import { api, ApiError } from "@/lib/api";
import { useMessages } from "@/lib/i18n/client";
import { loginPath } from "@/lib/session";
import { useSubmit } from "@/lib/useSubmit";
import { authMessages } from "./messages";
import { isEmail, isName, isPassword } from "./rules";

export function RegisterForm({ next }: { next: string }) {
  const t = useMessages(authMessages);
  const errorText = useErrorText();
  const toast = useToast();
  const router = useRouter();
  const [name, setName] = useState("");
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [checked, setChecked] = useState(false);

  const { busy, error, submit } = useSubmit(async () => {
    setChecked(true);
    if (!isName(name) || !isEmail(email) || !isPassword(password)) return;
    await api.post("/auth/register", { display_name: name.trim(), email: email.trim(), password });
    toast(t.welcome);
    router.push(next);
    router.refresh();
  });
  const taken = error instanceof ApiError && error.code === "conflict";

  return (
    <form onSubmit={submit} noValidate className="grid gap-5">
      <div>
        <h1 className="text-3xl">{t.register}</h1>
        <p className="mt-1 text-muted">{t.registerLead}</p>
      </div>
      {Boolean(error) && (
        <FormError>
          {taken ? (
            <>
              {t.taken}{" "}
              <span className="flex gap-4">
                <Link href={loginPath(next)} className="font-semibold underline">
                  {t.takenLogin}
                </Link>
                <Link href="/forgot-password" className="font-semibold underline">
                  {t.takenReset}
                </Link>
              </span>
            </>
          ) : (
            errorText(error)
          )}
        </FormError>
      )}
      <TextField
        label={t.name}
        name="name"
        autoComplete="nickname"
        value={name}
        onChange={(event) => setName(event.target.value)}
        hint={t.nameHint}
        error={checked && !isName(name) && t.nameError}
      />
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
        autoComplete="new-password"
        dir="ltr"
        value={password}
        onChange={(event) => setPassword(event.target.value)}
        hint={t.passwordHint}
        error={checked && !isPassword(password) && t.passwordError}
      />
      <Button type="submit" disabled={busy}>
        {t.register}
      </Button>
      <p>
        {t.haveAccount}{" "}
        <Link href={next === "/" ? "/login" : loginPath(next)} className="link">
          {t.login}
        </Link>
      </p>
    </form>
  );
}
