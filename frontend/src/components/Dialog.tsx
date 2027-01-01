"use client";

import { useId, useLayoutEffect, useRef, useState, type ReactNode } from "react";
import { useMessages } from "@/lib/i18n/client";
import { useUnsent } from "@/lib/useUnsent";
import { Button } from "./Button";
import { CloseButton } from "./CloseButton";
import { shared } from "./messages";

/** A window over the page. Render it only while it is needed. */
export function Dialog({ title, actions, wide = false, unsent = false, onClose, children }: { title: ReactNode; /** There are changes that nobody sent yet, so closing asks first. */ unsent?: boolean; /** Buttons beside the one that closes. */ actions?: ReactNode; /** For pictures, which need the room. */ wide?: boolean; onClose: () => void; children: ReactNode }) {
  const id = useId();
  const t = useMessages(shared);
  const dialog = useRef<HTMLDialogElement>(null);
  const [asking, setAsking] = useState(false);
  useUnsent(unsent);
  const close = () => (unsent ? setAsking(true) : onClose());

  // Before the browser removes the window, so that it can give the focus back to the button that opened it.
  useLayoutEffect(() => {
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
        close();
      }}
      onClose={() => {
        // When Escape is pressed again and again, the browser closes the window without asking anybody.
        if (dialog.current?.open !== false) return;
        if (unsent) dialog.current.showModal();
        close();
      }}
      className={`m-auto max-h-[calc(100dvh-32px)] w-[calc(100%-32px)] ${wide ? "max-w-5xl" : "max-w-lg"} overflow-auto rounded-xl bg-paper p-6 text-ink backdrop:bg-ink/60`}
    >
      <div className="mb-4 flex items-start justify-between gap-4">
        <h2 id={id} className="text-xl">
          {title}
        </h2>
        <div className="-m-2 flex">
          {actions}
          <CloseButton onClick={close} />
        </div>
      </div>
      {asking && unsent && (
        <div role="alertdialog" aria-label={t.unsent} className="sticky top-0 z-10 mb-4 rounded-lg bg-warn-soft p-4">
          <p className="font-semibold">{t.unsent}</p>
          <div className="mt-2 flex flex-wrap gap-2">
            <Button size="sm" autoFocus onClick={() => setAsking(false)}>
              {t.keepWriting}
            </Button>
            <Button size="sm" variant="plain" onClick={onClose}>
              {t.throwAway}
            </Button>
          </div>
        </div>
      )}
      {children}
    </dialog>
  );
}
