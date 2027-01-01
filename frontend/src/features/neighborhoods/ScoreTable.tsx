"use client";

import { useFormat, useMessages } from "@/lib/i18n/client";
import type { Time } from "@/features/map/messages";
import type { Score } from "@/lib/types";
import { placeMessages } from "./messages";

const filled = (value: number | null, step: number) => `${Math.max(0, Math.min(1, (value ?? 0) - step)) * 100}%`;

/** Without a score there are not enough ratings yet. `shown` is the score that the map shows at this moment, which is not the overall one. */
export function ScoreTable({ score, shown }: { score: Score | null; shown?: Time }) {
  const t = useMessages(placeMessages);
  const format = useFormat();
  if (!score || score.overall === null)
    return (
      <section aria-label={t.scores}>
        <p className="rounded-lg bg-wash px-4 py-3 text-[15px]">{t.few}</p>
      </section>
    );
  const rows = [
    [t.day, score.day, "day"],
    [t.night, score.night, "night"],
    [t.theft, score.theft_safety, null],
    [t.solo, score.solo_comfort, null],
  ] as const;
  return (
    <section aria-label={t.scores}>
      <p className="flex items-center gap-3">
        <strong className="font-display text-[40px] font-normal leading-none">{format.score(score.overall)}</strong>
        <span className="leading-snug">
          <span className="font-semibold">{t.overall}</span>
          <br />
          <span className="text-sm text-muted">{t.ratings(score.rating_count, format.number(score.rating_count))}</span>
        </span>
      </p>
      <dl className="mt-4 grid grid-cols-[auto_1fr_auto] items-center gap-x-3.5 gap-y-2.5 text-[15px]">
        {rows.map(([label, value, time]) => (
          <div key={label} className="contents">
            <dt className="leading-snug">
              {label}
              {time && time === shown && <span className="block text-[13px] text-muted">{t.onMap}</span>}
            </dt>
            <dd aria-hidden="true" className="flex gap-1">
              {[0, 1, 2, 3, 4].map((step) => (
                <span key={step} className="h-2 flex-1 overflow-hidden rounded-[3px] bg-line">
                  <span className="block h-full bg-teal" style={{ width: filled(value, step) }} />
                </span>
              ))}
            </dd>
            <dd className="font-bold">{format.score(value)}</dd>
          </div>
        ))}
      </dl>
    </section>
  );
}
