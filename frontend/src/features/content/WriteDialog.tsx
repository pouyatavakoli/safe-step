"use client";

import { useState } from "react";
import { Button } from "@/components/Button";
import { Dialog } from "@/components/Dialog";
import { TextArea } from "@/components/Field";
import { FormError } from "@/components/FormError";
import { shared } from "@/components/messages";
import { Loading, LoadError } from "@/components/Status";
import { useToast } from "@/components/Toast";
import { useErrorText } from "@/components/useErrorText";
import { placeApi } from "@/features/cities/cities";
import { usePlaceName } from "@/features/map/usePlaceName";
import { reviewMessages } from "@/features/reviews/messages";
import { PicturePicker } from "@/features/reviews/PicturePicker";
import { StarPicker } from "@/features/reviews/StarPicker";
import { useAspectName, useAspects } from "@/features/reviews/useAspects";
import { usePictures } from "@/features/reviews/usePictures";
import { api } from "@/lib/api";
import { useMessages } from "@/lib/i18n/client";
import type { Content, PlaceRef, ReviewDraft } from "@/lib/types";
import { useSubmit } from "@/lib/useSubmit";
import { contentMessages } from "./messages";
import { isTooLong } from "./rules";

type Props = { place: PlaceRef; /** The review to change. Without it, this writes a new one. */ review?: Content; onClose: () => void; onSaved: (content: Content) => void };

/** The one window for a review: stars, a text and pictures. At least one of the three, and none of them in particular. */
export function WriteDialog({ place, review, onClose, onSaved }: Props) {
  const t = useMessages(contentMessages);
  const r = useMessages(reviewMessages);
  const s = useMessages(shared);
  const nameOf = usePlaceName();
  const aspectName = useAspectName();
  const toast = useToast();
  const errorText = useErrorText();
  const { aspects, error: aspectsError, reload } = useAspects();
  const [first] = useState(() => new Map(review?.aspects.map(({ aspect_id, stars }) => [aspect_id, stars])));
  const [stars, setStars] = useState<ReadonlyMap<number, number>>(first);
  const [body, setBody] = useState(review?.body ?? "");
  const pictures = usePictures(review?.images ?? []);
  const [checked, setChecked] = useState(false);

  // What an admin has switched off since stays in the review until its writer clears it.
  const old = (review?.aspects ?? []).filter((rated) => !aspects?.some((aspect) => aspect.id === rated.aspect_id)).map(({ aspect_id, label }) => ({ id: aspect_id, label }));
  const starsChanged = stars.size !== first.size || [...stars].some(([id, value]) => first.get(id) !== value);
  const unsent = starsChanged || body !== (review?.body ?? "") || pictures.changed;
  const empty = !stars.size && !body.trim() && !pictures.pictures.length && !review?.title;
  const tooLong = isTooLong(body);

  const { busy, error, submit } = useSubmit(async () => {
    setChecked(true);
    if (empty || tooLong || pictures.sending || pictures.failed) return;
    const draft: ReviewDraft = { body: body.trim(), aspects: [...stars].map(([aspect_id, value]) => ({ aspect_id, stars: value })), image_ids: pictures.ids };
    const saved = review ? await api.patch<Content>(`/contents/${review.id}`, draft) : await api.post<Content>(`${placeApi(place)}/contents`, draft);
    toast(review ? s.saved : t.published);
    onClose();
    onSaved(saved);
  });

  function rate(id: number, value: number | null) {
    const next = new Map(stars);
    if (value === null) next.delete(id);
    else next.set(id, value);
    setStars(next);
  }

  return (
    <Dialog title={review ? t.editReview(nameOf(place)) : t.writeTitle(nameOf(place))} unsent={unsent} onClose={onClose}>
      <form onSubmit={submit} noValidate className="grid gap-5">
        <p className="text-muted">{t.anyOfThree}</p>
        {review?.title && (
          <p>
            <span className="block text-sm text-muted">{t.keepsTitle}</span>
            <strong dir="auto" className="block">
              {review.title}
            </strong>
          </p>
        )}
        <section aria-label={r.rate}>
          <h3 className="text-base">{r.rate}</h3>
          <p className="mb-2 text-sm text-muted">{r.rateHint}</p>
          {aspectsError ? (
            <LoadError error={aspectsError} retry={reload} />
          ) : !aspects ? (
            <Loading />
          ) : (
            [...aspects, ...old].map((aspect) => <StarPicker key={aspect.id} name={aspectName(aspect)} value={stars.get(aspect.id) ?? null} onChange={(value) => rate(aspect.id, value)} />)
          )}
        </section>
        <TextArea label={t.body} dir="auto" value={body} onChange={(e) => setBody(e.target.value)} error={checked && tooLong && t.bodyTooLong} />
        <PicturePicker {...pictures} />
        {checked && empty && <FormError>{t.emptyReview}</FormError>}
        {checked && pictures.failed && <FormError>{t.pictureFailed}</FormError>}
        {Boolean(error) && <FormError>{errorText(error)}</FormError>}
        <Button type="submit" disabled={busy || pictures.sending} className="justify-self-start">
          {pictures.sending ? t.waitPictures : review ? s.save : t.publish}
        </Button>
      </form>
    </Dialog>
  );
}
