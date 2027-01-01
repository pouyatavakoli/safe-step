"use client";

import type { ReactNode } from "react";
import { ApiError } from "@/lib/api";
import { useMessages } from "@/lib/i18n/client";
import { useSubmit } from "@/lib/useSubmit";
import { Button } from "./Button";
import { Dialog } from "./Dialog";
import { FormError } from "./FormError";
import { shared } from "./messages";
import { useErrorText } from "./useErrorText";

type Props = { title: string; /** The text of the button that does it. */ action: string; onConfirm: () => Promise<unknown>; /** What to say when the server answers that it is in use or has changed. */ conflict?: string; onClose: () => void; children: ReactNode };

/** Asks before something that is hard to undo. It closes when the action works. */
export function ConfirmDialog({ title, action, onConfirm, conflict, onClose, children }: Props) {
  const s = useMessages(shared);
  const errorText = useErrorText();
  const { busy, error, submit } = useSubmit(async () => {
    await onConfirm();
    onClose();
  });
  return (
    <Dialog title={title} onClose={onClose}>
      <div className="grid gap-4">
        <div>{children}</div>
        {Boolean(error) && <FormError>{conflict && error instanceof ApiError && error.code === "conflict" ? conflict : errorText(error)}</FormError>}
        <div className="flex gap-2">
          <Button disabled={busy} onClick={() => submit()}>
            {action}
          </Button>
          <Button variant="plain" onClick={onClose}>
            {s.cancel}
          </Button>
        </div>
      </div>
    </Dialog>
  );
}
