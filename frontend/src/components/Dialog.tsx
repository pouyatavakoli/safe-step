"use client";

import { useId, useLayoutEffect, useRef, type ReactNode } from "react";
import { CloseButton } from "./CloseButton";

/** A window over the page. Render it only while it is needed. */
export function Dialog({ title, actions, onClose, children }: { title: ReactNode; /** Buttons beside the one that closes. */ actions?: ReactNode; onClose: () => void; children: ReactNode }) {
  const id = useId();
  const dialog = useRef<HTMLDialogElement>(null);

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
        onClose();
      }}
      className="m-auto max-h-[calc(100dvh-32px)] w-[calc(100%-32px)] max-w-lg overflow-auto rounded-xl bg-paper p-6 text-ink backdrop:bg-ink/60"
    >
      <div className="mb-4 flex items-start justify-between gap-4">
        <h2 id={id} className="text-xl">
          {title}
        </h2>
        <div className="-m-2 flex">
          {actions}
          <CloseButton onClick={onClose} />
        </div>
      </div>
      {children}
    </dialog>
  );
}
