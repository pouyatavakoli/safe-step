"use client";

import { useState } from "react";
import { Button } from "@/components/Button";
import { TextArea } from "@/components/Field";
import { FormError } from "@/components/FormError";
import { Loading, LoadError } from "@/components/Status";
import { useErrorText } from "@/components/useErrorText";
import { useGate } from "@/components/useGate";
import { api } from "@/lib/api";
import { useMessages } from "@/lib/i18n/client";
import { useSession } from "@/lib/session";
import type { Content } from "@/lib/types";
import { useApi } from "@/lib/useApi";
import { useUnsent } from "@/lib/useUnsent";
import { useSubmit } from "@/lib/useSubmit";
import { contentMessages } from "./messages";
import { isTooLong } from "./rules";
import { ActionButton, Entry } from "./PostCard";

const deepest = 4;

/** The replies under a review, and forms to answer the review or any reply. */
export function Thread({ root, onCount }: { root: Content; onCount: (count: number) => void }) {
  const t = useMessages(contentMessages);
  const gate = useGate();
  const { data: replies, error, reload, setData } = useApi<Content[]>(`/contents/${root.id}/thread`);
  const [answering, setAnswering] = useState<number | null>(null);

  if (error) return <LoadError error={error} retry={reload} />;
  if (!replies) return <Loading />;
  const sent = () => {
    setAnswering(null);
    onCount(root.reply_count + 1);
    reload();
  };
  return (
    <div className="mt-3 grid gap-4 border-s-2 border-line ps-3.5">
      {replies.map((reply) => (
        <div key={reply.id} style={{ marginInlineStart: (Math.min(reply.depth, deepest) - 1) * 16 }}>
          <Entry
            content={reply}
            onChange={(next) => {
              setData(replies.map((other) => (other.id === next.id ? next : other)));
              if (next.status !== reply.status) onCount(root.reply_count + (next.status === "visible" ? 1 : -1));
            }}
            actions={reply.status === "visible" && <ActionButton onClick={() => gate(() => setAnswering(answering === reply.id ? null : reply.id))}>{t.reply}</ActionButton>}
          />
          {answering === reply.id && <ReplyForm parent={reply} onSent={sent} />}
        </div>
      ))}
      {root.status === "visible" && <ReplyForm parent={root} onSent={sent} />}
    </div>
  );
}

function ReplyForm({ parent, onSent }: { parent: Content; onSent: () => void }) {
  const t = useMessages(contentMessages);
  const me = useSession();
  const gate = useGate();
  const errorText = useErrorText();
  const [body, setBody] = useState("");
  useUnsent(body.trim() !== "");
  const [checked, setChecked] = useState(false);
  const wrong = body.trim() ? isTooLong(body) && t.bodyTooLong : t.bodyError;
  const { busy, error, submit } = useSubmit(async () => {
    setChecked(true);
    if (wrong) return;
    await api.post(`/contents/${parent.id}/replies`, { body: body.trim() });
    setBody("");
    setChecked(false);
    onSent();
  });
  // Guests log in before they write, so that no text is lost on the way.
  if (!me)
    return (
      <Button size="sm" variant="plain" className="mt-2 self-start justify-self-start" onClick={() => gate(() => {})}>
        {t.writeReply}
      </Button>
    );
  return (
    <form
      noValidate
      onSubmit={(event) => {
        event.preventDefault();
        gate(() => void submit());
      }}
      className="mt-2 grid gap-2"
    >
      <TextArea label={t.replyLabel} rows={2} dir="auto" value={body} onChange={(e) => setBody(e.target.value)} error={checked && wrong} />
      {Boolean(error) && <FormError>{errorText(error)}</FormError>}
      <Button type="submit" size="sm" variant="plain" disabled={busy} className="justify-self-start">
        {t.sendReply}
      </Button>
    </form>
  );
}
