"use client";

import { CheckBadgeIcon } from "@heroicons/react/24/outline";
import { Badge } from "@/components/Badge";
import { useFormat, useLocale, useMessages } from "@/lib/i18n/client";
import type { SafetyLine } from "@/lib/types";
import { safetyMessages } from "./messages";
import { useSafety } from "./useSafety";

export function SafetySummary({ lines }: { lines: SafetyLine[] }) {
  const t = useMessages(safetyMessages);
  const format = useFormat();
  const list = new Intl.ListFormat(useLocale(), { type: "unit", style: "short" });
  const { describe } = useSafety();
  return (
    <section>
      <h3 className="text-base">{t.title}</h3>
      {lines.length === 0 && <p className="text-muted">{t.empty}</p>}
      <ul className="divide-y divide-line">
        {lines.map(({ option_ids, supporters, opposers, confirmed }) => (
          <li key={option_ids.join()} className="py-3">
            <p className="flex flex-wrap items-center justify-between gap-2 font-semibold">
              {list.format(describe(option_ids))}
              {confirmed && (
                <Badge tone="ok">
                  <CheckBadgeIcon className="size-4" />
                  {t.confirmed}
                </Badge>
              )}
            </p>
            <p className="text-sm text-muted">
              {t.agree(format.number(supporters))}
              {opposers > 0 && ` · ${t.disagree(format.number(opposers))}`}
            </p>
          </li>
        ))}
      </ul>
    </section>
  );
}
