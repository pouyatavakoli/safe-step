"use client";

import { useEffect, useState } from "react";
import { Button } from "@/components/Button";
import { TextField } from "@/components/Field";
import { FormError } from "@/components/FormError";
import { useErrorText } from "@/components/useErrorText";
import { api, ApiError } from "@/lib/api";
import { useFormat, useMessages } from "@/lib/i18n/client";
import { useSubmit } from "@/lib/useSubmit";
import { authMessages } from "./messages";
import { isEmail } from "./rules";

const pause = 60;

/** Asks for an email address and sends a link to it. The answer never says whether the account exists. */
export function EmailLinkForm({ kind }: { kind: "password/forgot" | "email/resend" }) {
  const t = useMessages(authMessages);
  const errorText = useErrorText();
  const [email, setEmail] = useState("");
  const [checked, setChecked] = useState(false);
  const [step, setStep] = useState<"write" | "sent" | "correct">("write");
  const send = () => api.post(`/auth/${kind}`, { email: email.trim() });
  const { busy, error, submit } = useSubmit(async () => {
    setChecked(true);
    if (!isEmail(email)) return;
    await send();
    setStep("sent");
  });

  if (step === "sent") return <LinkSent email={email.trim()} send={send} onCorrect={() => setStep("correct")} />;
  return (
    <form onSubmit={submit} noValidate className="grid gap-5">
      {Boolean(error) && <FormError>{errorText(error)}</FormError>}
      <TextField
        label={t.email}
        type="email"
        name="email"
        autoComplete="email"
        dir="ltr"
        autoFocus={step === "correct"}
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

function LinkSent({ email, send, onCorrect }: { email: string; send: () => Promise<unknown>; onCorrect: () => void }) {
  const t = useMessages(authMessages);
  const format = useFormat();
  const errorText = useErrorText();
  const [sentAt, setSentAt] = useState(Date.now);
  const left = useSecondsLeft(sentAt);
  const { busy, error, submit } = useSubmit(async () => {
    try {
      await send();
    } catch (problem) {
      // A request that never arrived sent nothing, so there is nothing to wait for.
      if (!(problem instanceof ApiError && problem.code === "network")) setSentAt(Date.now());
      throw problem;
    }
    setSentAt(Date.now());
  });
  return (
    <div className="grid gap-4">
      <div role="status" className="rounded-lg bg-ok-soft px-4 py-3 text-ok">
        <p>{t.linkSent}</p>
        <p className="mt-1 [overflow-wrap:anywhere]">
          {t.sentTo} <bdi dir="ltr">{email}</bdi>
        </p>
      </div>
      {Boolean(error) && <FormError>{errorText(error)}</FormError>}
      {/* Outside the status above, so a screen reader does not read every second. */}
      <div className="flex flex-wrap gap-2">
        <Button disabled={busy || left > 0} onClick={() => submit()} className="tabular-nums">
          {left > 0 ? t.sendAgainIn(format.number(left)) : t.sendAgain}
        </Button>
        <Button variant="plain" onClick={onCorrect}>
          {t.otherAddress}
        </Button>
      </div>
    </div>
  );
}

/** Seconds until the pause after `since` is over. It reads the clock, because browsers slow down timers in the background. */
function useSecondsLeft(since: number) {
  const [now, setNow] = useState(since);
  useEffect(() => {
    const timer = setInterval(() => {
      setNow(Date.now());
      if (Date.now() >= since + pause * 1000) clearInterval(timer);
    }, 1000);
    return () => clearInterval(timer);
  }, [since]);
  // Right after sending again, `now` is still the last tick of the time before.
  return Math.min(pause, Math.max(0, Math.ceil((since - now) / 1000 + pause)));
}
