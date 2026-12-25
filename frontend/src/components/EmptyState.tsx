import type { ReactNode } from "react";
import { CatDrawing } from "./Cat";

export function EmptyState({ title, children }: { title: ReactNode; children?: ReactNode }) {
  return (
    <div className="flex flex-col items-center gap-3 px-5 py-12 text-center text-muted">
      <svg viewBox="-18 -20 36 26" className="h-20 w-28" aria-hidden="true">
        <CatDrawing />
      </svg>
      <p className="max-w-[44ch] font-semibold text-ink">{title}</p>
      {children}
    </div>
  );
}
