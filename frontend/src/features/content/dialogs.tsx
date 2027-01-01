"use client";

import { useState } from "react";
import { Button } from "@/components/Button";
import { ConfirmDialog } from "@/components/ConfirmDialog";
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
import { isTitle, isTooLong, limits } from "./rules";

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
  const bodyWrong = content.kind === "comment" && !body.trim() ? t.bodyError : isTooLong(body) && t.bodyTooLong;
  const { busy, error, submit } = useSubmit(async () => {
    setChecked(true);
    if (titleWrong || bodyWrong) return;
    onSaved(await api.patch<Content>(`/contents/${content.id}`, { title: title.trim(), body: body.trim() }));
    onClose();
  });
  return (
    <Dialog title={t.editTitle} unsent={title !== content.title || body !== content.body} onClose={onClose}>
      <form onSubmit={submit} noValidate className="grid gap-4">
        {hasTitle && <TextField label={t.title} value={title} onChange={(e) => setTitle(e.target.value)} error={checked && titleWrong && t.titleError} dir="auto" />}
        <TextArea label={t.body} value={body} onChange={(e) => setBody(e.target.value)} error={checked && bodyWrong} dir="auto" />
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
  const toast = useToast();
  return (
    <ConfirmDialog
      title={t.deleteTitle}
      action={t.delete}
      onClose={onClose}
      onConfirm={async () => {
        await api.delete(`/contents/${content.id}`);
        toast(t.deletedDone);
        onDeleted();
      }}
    >
      {t.deleteLead}
    </ConfirmDialog>
  );
}

/** What people may say about each kind of thing. */
const reasonsFor = { contents: ["Unkind language", "Spam", "Out of date", "Dangerous advice", "Other"], cats: ["Unkind language", "Spam", "Other"], users: ["Unkind language", "Spam", "Dangerous advice", "Other"] };

/** Reports a post, a cat or a person to the admins. */
export function ReportDialog({ about, id, onClose }: { about: keyof typeof reasonsFor; id: number; onClose: () => void }) {
  const t = useMessages(contentMessages);
  const toast = useToast();
  const errorText = useErrorText();
  const reasons = Object.entries(t.reasons).filter(([key]) => reasonsFor[about].includes(key));
  const [reason, setReason] = useState(reasons[0]![0]);
  const [details, setDetails] = useState("");
  const { busy, error, submit } = useSubmit(async () => {
    await api.post(`/${about}/${id}/reports`, { reason, details: details.trim() });
    toast(t.reported);
    onClose();
  });
  const already = error instanceof ApiError && error.code === "conflict";
  return (
    <Dialog title={t.reportTitle} unsent={Boolean(details.trim())} onClose={onClose}>
      <form onSubmit={submit} className="grid gap-4">
        <p className="text-muted">{t.reportLeads[about]}</p>
        <SelectField label={t.reason} value={reason} onChange={(e) => setReason(e.target.value)}>
          {reasons.map(([key, label]) => (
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

/** For admins: hides a post from everyone, or shows it again. */
export function ModerateDialog({ content, onClose, onSaved }: Props & { onSaved: (content: Content) => void }) {
  const t = useMessages(contentMessages);
  const toast = useToast();
  const errorText = useErrorText();
  const [reason, setReason] = useState("");
  const [checked, setChecked] = useState(false);
  const removed = content.status !== "removed";
  const wrong = !reason.trim() || [...reason.trim()].length > limits.moderation;
  const { busy, error, submit } = useSubmit(async () => {
    setChecked(true);
    if (wrong) return;
    const next = await api.patch<Content>(`/admin/contents/${content.id}`, { removed, reason: reason.trim() });
    toast(removed ? t.removedDone : t.restoredDone);
    onSaved(next);
    onClose();
  });
  return (
    <Dialog title={removed ? t.removeTitle : t.restoreTitle} onClose={onClose}>
      <form onSubmit={submit} noValidate className="grid gap-4">
        <p className="text-muted">{removed ? t.removeLead : t.restoreLead}</p>
        <TextField label={t.removeReason} dir="auto" value={reason} onChange={(e) => setReason(e.target.value)} error={checked && wrong && t.reasonError} />
        {Boolean(error) && <FormError>{errorText(error)}</FormError>}
        <Button type="submit" disabled={busy} className="justify-self-start">
          {removed ? t.remove : t.restore}
        </Button>
      </form>
    </Dialog>
  );
}
