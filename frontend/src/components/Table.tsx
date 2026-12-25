import type { ReactNode } from "react";

/**
 * A table. On phones each row becomes a card, so every `<td>` needs the title of its column in `data-label`.
 * Cells with buttons have the class `actions` instead, and cells with a checkbox `pick`.
 */
export function Table({ label, head, children }: { label: string; head: ReactNode; children: ReactNode }) {
  return (
    <div role="region" aria-label={label} tabIndex={0} className="relative overflow-x-auto rounded-xl border border-line bg-paper">
      <table className="data-table">
        <thead>
          <tr>{head}</tr>
        </thead>
        <tbody>{children}</tbody>
      </table>
    </div>
  );
}
