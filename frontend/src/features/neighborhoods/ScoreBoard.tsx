"use client";

import { CheckIcon, ChevronDownIcon } from "@heroicons/react/24/outline";
import { useState } from "react";
import type { Time } from "@/features/map/messages";
import { useAspectName, useAspects } from "@/features/reviews/useAspects";
import { useFormat, useMessages } from "@/lib/i18n/client";
import { knownScore } from "@/lib/score";
import type { AspectScore, Score } from "@/lib/types";
import { placeMessages } from "./messages";

type Props = { score: Score | null; /** The score that the map shows at this moment. */ shown?: Time; /** The key of the aspect whose reviews are shown, or nothing. */ chosen?: string; onChoose?: (key: string) => void };

/** The overall score, the aspects that enough reviews rate, and the others behind a button. Each aspect with a score filters the reviews. */
export function ScoreBoard({ score: given, shown, chosen = "", onChoose = () => {} }: Props) {
  const t = useMessages(placeMessages);
  const format = useFormat();
  const nameOf = useAspectName();
  const { aspects = [] } = useAspects();
  const score = knownScore(given);
  const rated = score?.aspects ?? [];
  const enough = rated.filter((aspect) => aspect.enough);
  const few = rated.filter((aspect) => !aspect.enough);
  const never = aspects.filter((aspect) => !rated.some((one) => one.key === aspect.key));
  const row = (aspect: AspectScore) => (
    <li key={aspect.key}>
      <AspectRow aspect={aspect} onMap={aspect.key === shown} pressed={aspect.key === chosen} onPress={() => onChoose(aspect.key === chosen ? "" : aspect.key)} />
    </li>
  );
  // A link that names one of the aspects behind the button shows it at once.
  const [openFirst] = useState(() => few.some((aspect) => aspect.key === chosen));
  return (
    <section aria-label={t.scores}>
      {score ? (
        <p className="flex items-center gap-3">
          <strong className={`font-display text-[40px] font-normal leading-none ${score.enough ? "" : "text-muted"}`}>{format.score(score.overall)}</strong>
          <span className="leading-snug">
            <span className="font-semibold">{t.overall}</span>
            <br />
            <span className="text-sm text-muted">{t.ratings(score.review_count, format.number(score.review_count))}</span>
          </span>
        </p>
      ) : (
        <p className="rounded-lg bg-wash px-4 py-3 text-[15px]">{t.none}</p>
      )}
      {score && !score.enough && <p className="mt-3 rounded-lg bg-wash px-4 py-3 text-[15px]">{t.few}</p>}
      {enough.length > 0 && (
        <>
          <ul className="-mx-2 mt-3 grid gap-0.5">{enough.map(row)}</ul>
          <p className="mt-1 text-[13px] text-muted">{t.press}</p>
        </>
      )}
      {few.length + never.length > 0 && (
        <details open={openFirst} className="group mt-3 border-y border-line">
          <summary className="flex min-h-11 list-none items-center gap-2 font-semibold [&::-webkit-details-marker]:hidden">
            {t.notEnough}
            <span className="font-normal text-muted">({format.number(few.length + never.length)})</span>
            <ChevronDownIcon className="ms-auto size-5 shrink-0 transition-transform group-open:rotate-180" />
          </summary>
          <p className="text-sm text-muted">{t.notEnoughLead}</p>
          <ul className="-mx-2 grid gap-0.5 pb-3 pt-1">
            {few.map(row)}
            {never.map((aspect) => (
              <li key={aspect.key} className="flex min-h-11 items-center justify-between gap-3 px-2 py-1 text-[15px] text-muted">
                <span dir="auto">{nameOf(aspect)}</span>
                <span className="shrink-0 text-[13px]">{t.noReviews}</span>
              </li>
            ))}
          </ul>
        </details>
      )}
    </section>
  );
}

const filled = (value: number, step: number) => `${Math.max(0, Math.min(1, value - step)) * 100}%`;

function AspectRow({ aspect, onMap, pressed, onPress }: { aspect: AspectScore; onMap: boolean; pressed: boolean; onPress: () => void }) {
  const t = useMessages(placeMessages);
  const format = useFormat();
  const nameOf = useAspectName();
  const { score, review_count, enough } = aspect;
  return (
    <button
      type="button"
      aria-pressed={pressed}
      onClick={onPress}
      className={`grid min-h-11 w-full grid-cols-[minmax(0,1fr)_minmax(64px,7rem)_2.25rem] items-center gap-x-3 rounded-lg px-2 py-1.5 text-start text-[15px] leading-snug -outline-offset-2 hover:bg-wash aria-pressed:bg-wash aria-pressed:ring-2 aria-pressed:ring-inset aria-pressed:ring-ink ${enough ? "" : "text-muted"}`}
    >
      <span className="min-w-0">
        <span dir="auto" className={enough ? "font-semibold" : ""}>
          {nameOf(aspect)}
        </span>
        {pressed && <CheckIcon className="ms-1 inline size-4" />}
        <span className="block text-[13px] font-normal text-muted">
          {[t.ratings(review_count, format.number(review_count)), onMap && enough && t.onMap].filter(Boolean).join(" · ")}
        </span>
      </span>{" "}
      <span aria-hidden="true" className="flex gap-1">
        {[0, 1, 2, 3, 4].map((step) => (
          <span key={step} className="h-2 flex-1 overflow-hidden rounded-[3px] bg-line">
            <span className={`block h-full ${enough ? "bg-teal" : "bg-field"}`} style={{ width: filled(score, step) }} />
          </span>
        ))}
      </span>{" "}
      <span className={`text-end ${enough ? "font-bold" : ""}`}>{format.score(score)}</span>
    </button>
  );
}
