"use client";

import { ChevronDownIcon, ChevronUpIcon } from "@heroicons/react/24/outline";
import { useRef } from "react";
import { useToast } from "@/components/Toast";
import { useErrorText } from "@/components/useErrorText";
import { useGate } from "@/components/useGate";
import { api } from "@/lib/api";
import { useFormat, useMessages } from "@/lib/i18n/client";
import type { Content } from "@/lib/types";
import { contentMessages } from "./messages";

type Vote = Pick<Content, "score" | "my_vote">;

/** Nobody can vote on what they wrote, so there it is only the score. */
export function VoteBox({ content, mine = false, onChange, onSaved }: { content: Content; mine?: boolean; onChange: (vote: Vote) => void; /** The server has the vote. */ onSaved?: () => void }) {
  const t = useMessages(contentMessages);
  const format = useFormat();
  const gate = useGate();
  const toast = useToast();
  const errorText = useErrorText();
  const busy = useRef(false);
  const { score, my_vote } = content;

  async function vote(button: 1 | -1) {
    if (busy.current) return;
    busy.current = true;
    const value = my_vote === button ? 0 : button;
    onChange({ score: score - my_vote + value, my_vote: value });
    try {
      onChange(await api.put<Vote>(`/contents/${content.id}/vote`, { value }));
      onSaved?.();
    } catch (error) {
      onChange({ score, my_vote });
      toast(errorText(error));
    } finally {
      busy.current = false;
    }
  }

  const button = "grid h-9 w-10 place-items-center text-muted -outline-offset-2 hover:bg-wash hover:text-ink aria-pressed:text-white [&:active>svg]:scale-125 [&>svg]:transition-transform";
  const total = (
    <strong aria-live="polite" className="text-sm">
      <span className="sr-only">{t.score} </span>
      <bdi>{format.number(score)}</bdi>
    </strong>
  );
  if (mine) return <div className="flex h-10 items-center justify-center rounded-lg border border-line bg-paper">{total}</div>;
  return (
    <div className="flex h-max flex-col items-center overflow-hidden rounded-lg border border-line bg-paper">
      <button type="button" aria-label={t.up} aria-pressed={my_vote === 1} onClick={() => gate(() => void vote(1))} className={`${button} aria-pressed:bg-ok`}>
        <ChevronUpIcon className="size-5" />
      </button>
      {total}
      <button type="button" aria-label={t.down} aria-pressed={my_vote === -1} onClick={() => gate(() => void vote(-1))} className={`${button} aria-pressed:bg-accent`}>
        <ChevronDownIcon className="size-5" />
      </button>
    </div>
  );
}
