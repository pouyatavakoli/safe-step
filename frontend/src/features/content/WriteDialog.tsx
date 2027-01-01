"use client";

import { useState } from "react";
import { Button } from "@/components/Button";
import { Choice } from "@/components/Choice";
import { Dialog } from "@/components/Dialog";
import { TextArea, TextField } from "@/components/Field";
import { FormError } from "@/components/FormError";
import { Loading, LoadError } from "@/components/Status";
import { useToast } from "@/components/Toast";
import { useErrorText } from "@/components/useErrorText";
import { placeApi } from "@/features/cities/cities";
import { usePlaceName } from "@/features/map/usePlaceName";
import { useSafety } from "@/features/safety/useSafety";
import { api } from "@/lib/api";
import { useMessages } from "@/lib/i18n/client";
import type { PlaceRef, Content, PostKind } from "@/lib/types";
import { useDelayed } from "@/lib/useDelayed";
import { useSubmit } from "@/lib/useSubmit";
import { contentMessages } from "./messages";
import { Photo } from "./PostCard";
import { isPhotoUrl, isTitle, isTooLong } from "./rules";

const unsure = 0;

export function WriteDialog({ place, onClose, onCreated }: { place: PlaceRef; onClose: () => void; onCreated: (content: Content) => void }) {
  const t = useMessages(contentMessages);
  const nameOf = usePlaceName();
  const toast = useToast();
  const errorText = useErrorText();
  const safety = useSafety();
  const [kind, setKind] = useState<PostKind>("review");
  const [title, setTitle] = useState("");
  const [body, setBody] = useState("");
  const [url, setUrl] = useState("");
  const [answers, setAnswers] = useState<Record<number, number>>({});
  const [checked, setChecked] = useState(false);

  const answered = Object.values(answers).some((id) => id !== unsure);
  const questions = (safety.dimensions ?? []).filter((dimension) => dimension.is_active);
  const optionIds = questions.map((question) => answers[question.id] ?? unsure).filter((id) => id !== unsure);
  const titleWrong = kind !== "note" && !isTitle(title) && !(kind === "photo" && !title.trim());
  const bodyTooLong = isTooLong(body);
  const urlWrong = kind === "photo" && !isPhotoUrl(url);
  const noteWrong = kind === "note" && (!optionIds.length || questions.some((question) => question.is_required && !answers[question.id]));

  // The address whose photo shows below the field, and the one that did not load.
  const settled = useDelayed(url.trim(), 500);
  const [brokenUrl, setBrokenUrl] = useState<string | null>(null);
  const previewed = settled === url.trim() && isPhotoUrl(settled);
  const broken = previewed && brokenUrl === settled;

  const { busy, error, submit } = useSubmit(async () => {
    setChecked(true);
    if (titleWrong || bodyTooLong || urlWrong || noteWrong) return;
    const content = await api.post<Content>(`${placeApi(place)}/contents`, {
      kind,
      title: kind === "note" ? "" : title.trim(),
      body: body.trim(),
      url: kind === "photo" ? url.trim() : "",
      option_ids: kind === "note" ? optionIds : [],
    });
    toast(t.published);
    onClose();
    onCreated(content);
  });

  return (
    <Dialog title={t.writeTitle(nameOf(place))} unsent={Boolean(title.trim() || body.trim() || url.trim()) || answered} onClose={onClose}>
      <form onSubmit={submit} noValidate className="grid gap-4">
        <Choice legend={t.kind} options={(Object.keys(t.kinds) as PostKind[]).map((value) => ({ value, label: t.kinds[value] }))} value={kind} onChange={setKind} />
        {kind === "note" && !safety.dimensions && (safety.error ? <LoadError error={safety.error} retry={safety.reload} /> : <Loading />)}
        {kind === "note" &&
          questions.map((question) => (
            <Choice
              key={question.id}
              legend={safety.nameOf(question)}
              options={[
                ...question.options.filter((option) => option.is_active).map((option) => ({ value: option.id, label: safety.nameOf(option) })),
                ...(question.is_required ? [] : [{ value: unsure, label: t.notSure }]),
              ]}
              value={answers[question.id] ?? (question.is_required ? null : unsure)}
              onChange={(value) => setAnswers({ ...answers, [question.id]: value })}
            />
          ))}
        {kind === "photo" && (
          <div>
            <TextField
              label={t.url}
              type="url"
              dir="ltr"
              value={url}
              onChange={(e) => {
                setUrl(e.target.value);
                setBrokenUrl(null);
              }}
              hint={t.urlHint}
              // A photo that does not load is only a warning, because the connection of the writer may be the reason.
              error={(checked && urlWrong && t.urlError) || (broken && t.photoNotLoading)}
            />
            {previewed && !broken && <Photo key={settled} url={settled} alt={title.trim() || t.photo} onFail={() => setBrokenUrl(settled)} />}
          </div>
        )}
        {kind !== "note" && (
          <TextField label={t.title} dir="auto" value={title} onChange={(e) => setTitle(e.target.value)} hint={t.titleHint} error={checked && titleWrong && t.titleError} />
        )}
        <TextArea label={t.bodyOptional} dir="auto" value={body} onChange={(e) => setBody(e.target.value)} error={checked && bodyTooLong && t.bodyTooLong} />
        {checked && noteWrong && <FormError>{t.noteError}</FormError>}
        {Boolean(error) && <FormError>{errorText(error)}</FormError>}
        <Button type="submit" disabled={busy} className="justify-self-start">
          {t.publish}
        </Button>
      </form>
    </Dialog>
  );
}
