import type { ReactNode } from "react";

const tones = { plain: "bg-line text-ink", ok: "bg-ok-soft text-ok", bad: "bg-accent-soft text-accent-deep", warn: "bg-warn-soft text-warn" };

export function Badge({ tone = "plain", children }: { tone?: keyof typeof tones; children: ReactNode }) {
  return <span className={`inline-flex items-center gap-1.5 rounded-md md:whitespace-nowrap px-2 py-0.5 text-[13px] font-semibold ${tones[tone]}`}>{children}</span>;
}
