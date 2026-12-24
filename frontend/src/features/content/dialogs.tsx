"use client";

import { useState } from "react";
import { Button } from "@/components/Button";
import { Dialog } from "@/components/Dialog";
import { SelectField, TextArea, TextField } from "@/components/Field";
import { FormError } from "@/components/FormError";
import { shared } from "@/components/messages";
import { useToast } from "@/components/Toast";
import { useErrorText } from "@/components/useErrorText";
import { api, ApiError } from "@/lib/api";
import { useMessages } from "@/lib/i18n/client";
import type { Content } from "@/lib/types";
import { useSubmit } from "@/lib/useSubmit";
import { contentMessages } from "./messages";
import { isTitle, limits } from "./rules";

type Props = { content: Content; onClose: () => void };

export function EditDialog({ content, onClose, onSaved }: Props & { onSaved: (content: Content) => void }) {
  const t = useMessages(contentMessages);
  const s = useMessages(shared);
  const errorText = useErrorText();
  const [title, setTitle] = useState(content.title);
  const [body, setBody] = useState(content.body);
  const [checked, setChecked] = useState(false);
  const hasTitle = content.kind !== "note" && content.kind !== "comment";
  const titleWrong = hasTitle && !isTitle(title) && !(content.kind === "photo" && !title.trim());
  const bodyWrong = content.kind === "comment" && !body.trim();
  const { busy, error, submit } = useSubmit(async () => {
    setChecked(true);
    if (titleWrong || bodyWrong) return;
    onSaved(await api.patch<Content>(`/contents/${content.id}`, { title: title.trim(), body: body.trim() }));
    onClose();
  });
  return (
    <Dialog title={t.editTitle} onClose={onClose}>
      <form onSubmit={submit} noValidate className="grid gap-4">
        {hasTitle && <TextField label={t.title} value={title} onChange={(e) => setTitle(e.target.value)} error={checked && titleWrong && t.titleError} dir="auto" />}
        <TextArea label={t.body} value={body} onChange={(e) => setBody(e.target.value)} error={checked && bodyWrong && t.bodyError} dir="auto" />
        {Boolean(error) && <FormError>{errorText(error)}</FormError>}
        <Button type="submit" disabled={busy} className="justify-self-start">
          {s.save}
        </Button>
      </form>
    </Dialog>
  );
}

export function DeleteDialog({ content, onClose, onDeleted }: Props & { onDeleted: () => void }) {
  const t = useMessages(contentMessages);
  const s = useMessages(shared);
  const toast = useToast();
  const errorText = useErrorText();
  const { busy, error, submit } = useSubmit(async () => {
    await api.delete(`/contents/${content.id}`);
    toast(t.deletedDone);
    onClose();
    onDeleted();
  });
  return (
    <Dialog title={t.deleteTitle} onClose={onClose}>
      <p>{t.deleteLead}</p>
      {Boolean(error) && <FormError>{errorText(error)}</FormError>}
      <div className="mt-5 flex gap-2">
        <Button disabled={busy} onClick={() => submit()}>
          {t.delete}
        </Button>
        <Button variant="plain" onClick={onClose}>
          {s.cancel}
        </Button>
      </div>
    </Dialog>
  );
}

export function ReportDialog({ content, onClose }: Props) {
  const t = useMessages(contentMessages);
  const toast = useToast();
  const errorText = useErrorText();
  const [reason, setReason] = useState(Object.keys(t.reasons)[0]!);
  const [details, setDetails] = useState("");
  const { busy, error, submit } = useSubmit(async () => {
    await api.post(`/contents/${content.id}/reports`, { reason, details: details.trim() });
    toast(t.reported);
    onClose();
  });
  const already = error instanceof ApiError && error.code === "conflict";
  return (
    <Dialog title={t.reportTitle} onClose={onClose}>
      <form onSubmit={submit} className="grid gap-4">
        <p className="text-muted">{t.reportLead}</p>
        <SelectField label={t.reason} value={reason} onChange={(e) => setReason(e.target.value)}>
          {Object.entries(t.reasons).map(([key, label]) => (
            <option key={key} value={key}>
              {label}
            </option>
          ))}
        </SelectField>
        <TextArea label={t.details} value={details} maxLength={limits.details} onChange={(e) => setDetails(e.target.value)} dir="auto" />
        {Boolean(error) && <FormError>{already ? t.alreadyReported : errorText(error)}</FormError>}
        <Button type="submit" disabled={busy} className="justify-self-start">
          {t.sendReport}
        </Button>
      </form>
    </Dialog>
  );
}
