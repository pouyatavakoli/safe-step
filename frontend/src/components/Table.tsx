"use client";

import { useLayoutEffect, useRef, type ReactNode } from "react";

/** Below this width of the frame, in pixels, rows are always cards. */
const phoneWidth = 640;

/**
 * A table. When it does not fit its frame, each row becomes a card, so every `<td>` needs the title of its column in
 * `data-label`. Cells with buttons have the class `actions` instead, and cells with a checkbox `pick`.
 */
export function Table({ label, head, children }: { label: string; head: ReactNode; children: ReactNode }) {
  const frame = useRef<HTMLDivElement>(null);
  const table = useRef<HTMLTableElement>(null);

  // How wide a table wants to be depends on its words, so it is measured. This runs before the browser shows it.
  const fit = () => {
    const [box, content] = [frame.current!, table.current!];
    content.classList.remove("is-cards");
    content.classList.toggle("is-roomy", box.clientWidth >= 600);
    content.classList.toggle("is-cards", box.clientWidth < phoneWidth || content.offsetWidth > box.clientWidth);
  };
  useLayoutEffect(fit);
  useLayoutEffect(() => {
    let width = frame.current!.clientWidth;
    const observer = new ResizeObserver(() => {
      if (!frame.current || frame.current.clientWidth === width) return;
      width = frame.current.clientWidth;
      fit();
    });
    observer.observe(frame.current!);
    void document.fonts?.ready.then(() => frame.current && fit());
    return () => observer.disconnect();
  }, []);

  return (
    <div ref={frame} role="region" aria-label={label} tabIndex={0} className="relative overflow-x-auto rounded-xl border border-line bg-paper">
      <table ref={table} className="data-table">
        <thead>
          <tr>{head}</tr>
        </thead>
        <tbody>{children}</tbody>
      </table>
    </div>
  );
}
