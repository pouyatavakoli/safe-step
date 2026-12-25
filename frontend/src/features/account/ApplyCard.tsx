"use client";

import { useState } from "react";
import { Button } from "@/components/Button";
import { TextArea } from "@/components/Field";
import { FormError } from "@/components/FormError";
import { Progress } from "@/components/Stats";
import { useErrorText } from "@/components/useErrorText";
import { api } from "@/lib/api";
import { useFormat, useMessages } from "@/lib/i18n/client";
import type { Me } from "@/lib/types";
import { useUnsent } from "@/lib/useUnsent";
import { useSubmit } from "@/lib/useSubmit";
import { accountMessages } from "./messages";

const longest = 1000;

/** Shows how close a user is to applying as an admin, and the form when they can. */
export function ApplyCard({ me }: { me: Me }) {
  const t = useMessages(accountMessages);
  const format = useFormat();
  const errorText = useErrorText();
  const [message, setMessage] = useState("");
  const [checked, setChecked] = useState(false);
  const [sent, setSent] = useState(false);
  const karmaNeeded = me.karma_to_apply;
  const karma = me.post_karma + me.comment_karma;
  useUnsent(!sent && message.trim() !== "");
  const valid = message.trim() !== "" && [...message.trim()].length <= longest;
  const { busy, error, submit } = useSubmit(async () => {
    setChecked(true);
    if (!valid) return;
    await api.post("/me/application", { message: message.trim() });
    setSent(true);
  });

  return (
    <section className="card grid gap-3">
      <h2 className="text-lg">{t.helpTitle}</h2>
      {sent || me.application === "pending" ? (
        <p role="status">
          {sent && `${t.applied} `}
          {t.pending}
        </p>
      ) : (
        <>
          <p className="text-[15px] text-muted">{me.application === "rejected" ? t.rejected : t.helpLead}</p>
          {karma < karmaNeeded ? (
            <>
              <Progress label={t.karma} value={karma} max={karmaNeeded} />
              <p className="text-sm">{t.helpProgress(format.number(karma), format.number(karmaNeeded))}</p>
            </>
          ) : (
            <form onSubmit={submit} noValidate className="grid gap-3">
              <TextArea label={t.applyLabel} hint={t.applyHint} dir="auto" value={message} onChange={(e) => setMessage(e.target.value)} error={checked && !valid && t.messageError} />
              {Boolean(error) && <FormError>{errorText(error)}</FormError>}
              <Button type="submit" disabled={busy}>
                {t.apply}
              </Button>
            </form>
          )}
        </>
      )}
    </section>
  );
}
