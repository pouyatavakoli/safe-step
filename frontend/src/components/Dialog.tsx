"use client";

import { XMarkIcon } from "@heroicons/react/24/outline";
import { useEffect, useId, useRef, type ReactNode } from "react";
import { useMessages } from "@/lib/i18n/client";
import { shared } from "./messages";

/** A window over the page. Render it only while it is needed. */
export function Dialog({ title, onClose, children }: { title: ReactNode; onClose: () => void; children: ReactNode }) {
  const t = useMessages(shared);
  const id = useId();
  const dialog = useRef<HTMLDialogElement>(null);

  useEffect(() => {
    const element = dialog.current;
    element?.showModal();
    return () => element?.close();
  }, []);

  return (
    <dialog
      ref={dialog}
      aria-labelledby={id}
      onCancel={(event) => {
        event.preventDefault();
        onClose();
      }}
      className="m-auto max-h-[calc(100dvh-32px)] w-[calc(100%-32px)] max-w-lg overflow-auto rounded-xl bg-paper p-6 text-ink backdrop:bg-ink/60"
    >
      <div className="mb-4 flex items-start justify-between gap-4">
        <h2 id={id} className="text-xl">
          {title}
        </h2>
        <button type="button" aria-label={t.close} onClick={onClose} className="-m-2 grid size-11 shrink-0 place-items-center rounded-lg hover:bg-wash">
          <XMarkIcon className="size-5" />
        </button>
      </div>
      {children}
    </dialog>
  );
}
