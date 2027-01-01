"use client";

import { PlusIcon } from "@heroicons/react/24/outline";
import { useState } from "react";
import { Button } from "@/components/Button";
import { Dialog } from "@/components/Dialog";
import { SelectField, TextArea } from "@/components/Field";
import { FormError } from "@/components/FormError";
import { useToast } from "@/components/Toast";
import { useErrorText } from "@/components/useErrorText";
import { api, ApiError } from "@/lib/api";
import { useFormat, useMessages } from "@/lib/i18n/client";
import type { MapArea, PlaceStatus } from "@/lib/types";
import { useSubmit } from "@/lib/useSubmit";
import { placeAdminMessages } from "./placeMessages";
import { maxPlaces, readPlaces } from "./placeNames";

type Props = { city: string; areas: readonly MapArea[]; onAdded: () => void };

/** The button that adds neighbourhoods to a city, with its window. */
export function AddPlaces(props: Props) {
  const t = useMessages(placeAdminMessages);
  const [open, setOpen] = useState(false);
  return (
    <>
      <Button size="sm" onClick={() => setOpen(true)}>
        <PlusIcon className="size-5" />
        {t.addPlaces}
      </Button>
      {open && <AddDialog {...props} onClose={() => setOpen(false)} />}
    </>
  );
}

/** How many wrong lines are named. The rest follow once these are right. */
const shownProblems = 5;

function AddDialog({ city, areas, onAdded, onClose }: Props & { onClose: () => void }) {
  const t = useMessages(placeAdminMessages);
  const format = useFormat();
  const toast = useToast();
  const errorText = useErrorText();
  const [text, setText] = useState("");
  const [status, setStatus] = useState<PlaceStatus>("locked");
  const [checked, setChecked] = useState(false);
  const places = readPlaces(text, areas);
  const wrong = places.filter((place) => place.problem);
  const tooMany = places.length > maxPlaces;
  const { busy, error, submit } = useSubmit(async () => {
    setChecked(true);
    if (!places.length || wrong.length || tooMany) return;
    await api.post(`/admin/cities/${city}/neighborhoods`, { neighborhoods: places.map(({ name, slug }) => ({ name, slug })), status });
    toast(t.placesAdded(places.length, format.number(places.length)));
    onAdded();
    onClose();
  });
  const conflict = error instanceof ApiError && error.code === "conflict";
  return (
    <Dialog title={t.addPlaces} unsent={Boolean(text.trim())} onClose={onClose}>
      <form onSubmit={submit} noValidate className="grid gap-4">
        <TextArea
          label={t.placeLines}
          hint={t.placeLinesHint}
          dir="auto"
          rows={8}
          value={text}
          onChange={(event) => setText(event.target.value)}
          error={checked && (!places.length ? t.noLines : tooMany ? t.tooMany(format.number(maxPlaces)) : wrong.length > 0 && t.wrongLines)}
        />
        {checked && !tooMany && wrong.length > 0 && (
          <ul aria-label={t.wrongLines} className="grid gap-1 text-sm text-accent [overflow-wrap:anywhere]">
            {wrong.slice(0, shownProblems).map(({ line, name, problem }) => (
              <li key={line}>{t.lineProblem(format.number(line), [...name].slice(0, 40).join(""), t.problems[problem!])}</li>
            ))}
            {wrong.length > shownProblems && <li>{t.moreProblems(format.number(wrong.length - shownProblems))}</li>}
          </ul>
        )}
        <SelectField label={t.startsAs} value={status} onChange={(event) => setStatus(event.target.value as PlaceStatus)}>
          <option value="locked">{t.status.locked}</option>
          <option value="open">{t.status.open}</option>
        </SelectField>
        {Boolean(error) && <FormError>{conflict ? t.placeExists : errorText(error)}</FormError>}
        <Button type="submit" disabled={busy} className="justify-self-start">
          {places.length ? t.addCount(places.length, format.number(places.length)) : t.addPlaces}
        </Button>
      </form>
    </Dialog>
  );
}
