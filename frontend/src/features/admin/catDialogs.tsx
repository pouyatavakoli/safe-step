"use client";

import { useState, type ReactNode } from "react";
import { Button } from "@/components/Button";
import { Choice } from "@/components/Choice";
import { ConfirmDialog } from "@/components/ConfirmDialog";
import { Dialog } from "@/components/Dialog";
import { SelectField, TextArea, TextField } from "@/components/Field";
import { FormError } from "@/components/FormError";
import { shared } from "@/components/messages";
import { Loading } from "@/components/Status";
import { useToast } from "@/components/Toast";
import { useErrorText } from "@/components/useErrorText";
import { careMessages } from "@/features/cats/careMessages";
import { donationMessages } from "@/features/cats/donationMessages";
import { HomeOptions, homeKey, useHomes } from "@/features/cats/homes";
import { catMessages } from "@/features/cats/messages";
import { activities, catNamePattern, maxCatName } from "@/features/cats/rules";
import { samePlace } from "@/features/cities/cities";
import { usePlaceName } from "@/features/map/usePlaceName";
import { api, ApiError } from "@/lib/api";
import { useMessages } from "@/lib/i18n/client";
import type { AdminCat, CatShop } from "@/lib/types";
import { useApi } from "@/lib/useApi";
import { useSubmit } from "@/lib/useSubmit";

export type CatAction = "change" | "hide" | "unhide";
type Props = { cat: AdminCat; onClose: () => void; onDone: () => void };

/** The windows with which an admin looks after one cat. */
export function CatActionDialog({ what, ...props }: Props & { what: CatAction }) {
  const t = useMessages(careMessages);
  const toast = useToast();
  const { cat, onClose, onDone } = props;
  if (what === "change") return <ChangeCat {...props} />;
  const setHidden = async (changes: object) => {
    await api.patch(`/admin/cats/${cat.id}`, changes);
    toast(t.done);
    onDone();
  };
  if (what === "hide") {
    return (
      <ReasonDialog title={t.hideOf(cat.name)} action={t.hide} onClose={onClose} onConfirm={(reason) => setHidden({ hidden: true, reason })}>
        {t.hideLead}
      </ReasonDialog>
    );
  }
  return (
    <ConfirmDialog title={t.unhideOf(cat.name)} action={t.unhide} onClose={onClose} onConfirm={() => setHidden({ hidden: false })}>
      <p dir="auto">{cat.hidden_reason}</p>
      <p className="text-muted">{t.unhideLead}</p>
    </ConfirmDialog>
  );
}

/** Asks for the reason that the other person will read. */
export function ReasonDialog({ title, action, onConfirm, onClose, children }: { title: string; action: string; onConfirm: (reason: string) => Promise<unknown>; onClose: () => void; children: ReactNode }) {
  const t = useMessages(donationMessages);
  const s = useMessages(shared);
  const errorText = useErrorText();
  const [reason, setReason] = useState("");
  const [checked, setChecked] = useState(false);
  const wrong = !reason.trim() || [...reason.trim()].length > 300;
  const { busy, error, submit } = useSubmit(async () => {
    setChecked(true);
    if (wrong) return;
    await onConfirm(reason.trim());
    onClose();
  });
  return (
    <Dialog title={title} onClose={onClose}>
      <form onSubmit={submit} noValidate className="grid gap-4">
        <div className="grid gap-2 text-muted">{children}</div>
        <TextArea label={t.reason} dir="auto" value={reason} onChange={(event) => setReason(event.target.value)} error={checked && wrong && t.reasonError} />
        <FormError>{error ? errorText(error) : null}</FormError>
        <div className="flex gap-2">
          <Button type="submit" disabled={busy}>
            {action}
          </Button>
          <Button variant="plain" onClick={onClose}>
            {s.cancel}
          </Button>
        </div>
      </form>
    </Dialog>
  );
}

const twoDigits = (n: number) => String(n).padStart(2, "0");
/** A moment as the day that a date field shows, on this person's clock. */
const dayOf = (date: Date) => `${date.getFullYear()}-${twoDigits(date.getMonth() + 1)}-${twoDigits(date.getDate())}`;

function ChangeCat(props: Props) {
  const t = useMessages(donationMessages);
  const { data: shop } = useApi<CatShop>("/cats/shop");
  if (shop) return <ChangeForm {...props} shop={shop} />;
  return (
    <Dialog title={t.changeOf(props.cat.name)} onClose={props.onClose}>
      <Loading />
    </Dialog>
  );
}

function ChangeForm({ cat, shop, onClose, onDone }: Props & { shop: CatShop }) {
  const t = useMessages(donationMessages);
  const c = useMessages(catMessages);
  const s = useMessages(shared);
  const nameOf = usePlaceName();
  const toast = useToast();
  const errorText = useErrorText();
  const firstDay = dayOf(new Date(cat.ends_at!));
  const [name, setName] = useState(cat.name);
  const [homeId, setHomeId] = useState(homeKey(cat));
  const [activity, setActivity] = useState(cat.activity);
  const [day, setDay] = useState(firstDay);
  const [[today, latest]] = useState(() => [dayOf(new Date()), dayOf(new Date(Date.now() + 729 * 86_400_000))]);
  const homes = useHomes(shop);
  // Its own neighbourhood may be locked by now. The cat can still stay there.
  const all = homes.some((one) => samePlace(one, cat)) ? homes : [{ ...cat, free: 0, name: nameOf(cat) }, ...homes];
  const nameWrong = !catNamePattern.test(name.trim());
  const dayWrong = day !== firstDay && !(day >= today! && day <= latest!);
  const { busy, error, submit } = useSubmit(async () => {
    if (nameWrong || dayWrong) return;
    const { city_slug, neighborhood_slug } = all.find((one) => homeKey(one) === homeId)!;
    const ends_at = day === firstDay ? undefined : new Date(`${day}T23:59:59`).toISOString();
    await api.patch(`/admin/cats/${cat.id}`, { name: name.trim(), city_slug, neighborhood_slug, activity, ends_at });
    toast(t.changed);
    onDone();
    onClose();
  });
  return (
    <Dialog title={t.changeOf(cat.name)} onClose={onClose}>
      <form onSubmit={submit} noValidate className="grid gap-4">
        <TextField label={t.name} dir="auto" autoComplete="off" maxLength={maxCatName} value={name} onChange={(event) => setName(event.target.value)} error={nameWrong && c.nameError} />
        <SelectField label={t.place} value={homeId} onChange={(event) => setHomeId(event.target.value)}>
          <HomeOptions homes={all} now={cat} />
        </SelectField>
        <Choice legend={t.does} options={activities.map((value) => ({ value, label: c.activities[value] }))} value={activity} onChange={setActivity} />
        <TextField label={t.lastDay} type="date" min={today} max={latest} value={day} onChange={(event) => setDay(event.target.value)} error={dayWrong && t.dayError} />
        <FormError>{error ? (error instanceof ApiError && error.code === "conflict" ? c.tooLate : errorText(error)) : null}</FormError>
        <Button type="submit" disabled={busy} className="justify-self-start">
          {s.save}
        </Button>
      </form>
    </Dialog>
  );
}
