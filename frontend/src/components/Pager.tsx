"use client";

import { useFormat, useMessages } from "@/lib/i18n/client";
import { Button } from "./Button";
import { shared } from "./messages";

type Props = { /** Counts from 0. */ page: number; pages: number; onPage: (page: number) => void; total: string };

/** The number of everything, and the buttons to turn pages when there is more than one. */
export function Pager({ page, pages, onPage, total }: Props) {
  const s = useMessages(shared);
  const format = useFormat();
  return (
    <div className="mt-4 flex flex-wrap items-center gap-3 text-[15px]">
      <span className="me-auto text-muted">{total}</span>
      {pages > 1 && (
        <>
          <Button variant="plain" size="sm" disabled={page === 0} onClick={() => onPage(page - 1)}>
            {s.previous}
          </Button>
          <span>{s.pageOf(format.number(page + 1), format.number(pages))}</span>
          <Button variant="plain" size="sm" disabled={page >= pages - 1} onClick={() => onPage(page + 1)}>
            {s.next}
          </Button>
        </>
      )}
    </div>
  );
}
