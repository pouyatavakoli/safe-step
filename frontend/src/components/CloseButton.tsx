"use client";

import { XMarkIcon } from "@heroicons/react/24/outline";
import { useMessages } from "@/lib/i18n/client";
import { shared } from "./messages";

/** The same button on everything that opens. */
export function CloseButton({ onClick, className = "hover:bg-wash" }: { onClick: () => void; className?: string }) {
  const t = useMessages(shared);
  return (
    <button type="button" aria-label={t.close} onClick={onClick} className={`grid size-11 shrink-0 place-items-center rounded-lg ${className}`}>
      <XMarkIcon className="size-5" />
    </button>
  );
}
