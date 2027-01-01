"use client";

import { useState } from "react";
import { Button } from "@/components/Button";
import { Dialog } from "@/components/Dialog";
import { TextField } from "@/components/Field";
import { FormError } from "@/components/FormError";
import { useErrorText } from "@/components/useErrorText";
import { ApiError } from "@/lib/api";
import { useMessages } from "@/lib/i18n/client";
import { useSubmit } from "@/lib/useSubmit";
import { placeAdminMessages } from "./placeMessages";
import { isName } from "./placeNames";

type Props = { name: string; /** What to say when another one has this name. */ exists: string; onSave: (name: string) => Promise<unknown>; onClose: () => void };

/** Changes the name of a city or a neighbourhood. */
export function RenameDialog({ name: before, exists, onSave, onClose }: Props) {
  const t = useMessages(placeAdminMessages);
  const errorText = useErrorText();
  const [name, setName] = useState(before);
  const [checked, setChecked] = useState(false);
  const { busy, error, submit } = useSubmit(async () => {
    setChecked(true);
    if (!isName(name)) return;
    if (name.trim() !== before) await onSave(name.trim());
    onClose();
  });
  return (
    <Dialog title={t.renamePlace(before)} unsent={name !== before} onClose={onClose}>
      <form onSubmit={submit} noValidate className="grid gap-4">
        <TextField label={t.name} hint={t.renameHint} dir="auto" value={name} onChange={(event) => setName(event.target.value)} error={checked && !isName(name) && t.nameError} />
        {Boolean(error) && <FormError>{error instanceof ApiError && error.code === "conflict" ? exists : errorText(error)}</FormError>}
        <Button type="submit" disabled={busy} className="justify-self-start">
          {t.saveName}
        </Button>
      </form>
    </Dialog>
  );
}
