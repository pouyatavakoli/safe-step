"use client";

import { useState } from "react";
import { Button } from "@/components/Button";
import { Choice } from "@/components/Choice";
import { ConfirmDialog } from "@/components/ConfirmDialog";
import { Dialog } from "@/components/Dialog";
import { FormError } from "@/components/FormError";
import { useToast } from "@/components/Toast";
import { useErrorText } from "@/components/useErrorText";
import { placeApi } from "@/features/cities/cities";
import { usePlaceName } from "@/features/map/usePlaceName";
import { api } from "@/lib/api";
import { useFormat, useMessages } from "@/lib/i18n/client";
import type { NeighborhoodDetail, Rating } from "@/lib/types";
import { useSubmit } from "@/lib/useSubmit";
import { placeMessages } from "./messages";

const questions = ["overall", "day_safety", "night_safety", "theft_risk", "solo_comfort"] as const;
const keys = [...questions, "familiarity"] as const;
const isComplete = (answers: Partial<Rating>): answers is Rating => keys.every((key) => answers[key] !== undefined);

type Props = { place: NeighborhoodDetail; onSaved: (place: NeighborhoodDetail) => void; onClose: () => void };

export function RateDialog({ place, onSaved, onClose }: Props) {
  const t = useMessages(placeMessages);
  const format = useFormat();
  const nameOf = usePlaceName();
  const toast = useToast();
  const errorText = useErrorText();
  const [first] = useState<Partial<Rating>>(place.my_rating ?? {});
  const [answers, setAnswers] = useState(first);
  const unsent = keys.some((key) => answers[key] !== first[key]);
  const [checked, setChecked] = useState(false);
  const [removing, setRemoving] = useState(false);
  const ref = { city_slug: place.city_slug, neighborhood_slug: place.slug, neighborhood_name: place.name };
  const path = `${placeApi(ref)}/rating`;

  const { busy, error, submit } = useSubmit(async () => {
    setChecked(true);
    if (!isComplete(answers)) return;
    onSaved(await api.put<NeighborhoodDetail>(path, answers));
    toast(t.thanks);
    onClose();
  });

  return (
    <>
      <Dialog title={t.rateTitle(nameOf(ref))} unsent={unsent} onClose={onClose}>
        <form onSubmit={submit} noValidate className="grid gap-5">
          {questions.map((key) => (
            <Choice
              key={key}
              legend={t.questions[key][0]}
              hint={t.questions[key][1]}
              options={[1, 2, 3, 4, 5].map((value) => ({ value, label: format.number(value) }))}
              value={answers[key] ?? null}
              onChange={(value) => setAnswers({ ...answers, [key]: value })}
            />
          ))}
          <Choice
            legend={t.familiarity}
            options={t.familiarityOptions.map((label, i) => ({ value: i + 1, label }))}
            value={answers.familiarity ?? null}
            onChange={(familiarity) => setAnswers({ ...answers, familiarity })}
          />
          {checked && !isComplete(answers) && <FormError>{t.unanswered}</FormError>}
          {Boolean(error) && <FormError>{errorText(error)}</FormError>}
          <div className="flex flex-wrap gap-2">
            <Button type="submit" disabled={busy}>
              {t.send}
            </Button>
            {place.my_rating && (
              <Button variant="danger" disabled={busy} onClick={() => setRemoving(true)}>
                {t.remove}
              </Button>
            )}
          </div>
        </form>
      </Dialog>
      {/* Beside the window and not in it, or Escape would close both. */}
      {removing && (
        <ConfirmDialog
          title={t.removeTitle(nameOf(ref))}
          action={t.remove}
          onClose={() => setRemoving(false)}
          onConfirm={async () => {
            onSaved(await api.delete<NeighborhoodDetail>(path));
            toast(t.removed);
            onClose();
          }}
        >
          {t.removeLead}
        </ConfirmDialog>
      )}
    </>
  );
}
