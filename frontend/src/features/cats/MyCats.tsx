"use client";

import { useState } from "react";
import { Badge } from "@/components/Badge";
import { Button, ButtonLink } from "@/components/Button";
import { Choice } from "@/components/Choice";
import { Dialog } from "@/components/Dialog";
import { EmptyState } from "@/components/EmptyState";
import { SelectField, TextField } from "@/components/Field";
import { FormError } from "@/components/FormError";
import { shared } from "@/components/messages";
import { Loading, LoadError } from "@/components/Status";
import { Switch } from "@/components/Switch";
import { useToast } from "@/components/Toast";
import { useErrorText } from "@/components/useErrorText";
import { usePlaceName } from "@/features/map/usePlaceName";
import { api, ApiError } from "@/lib/api";
import { useFormat, useLocale, useMessages } from "@/lib/i18n/client";
import type { CatShop, MyCat } from "@/lib/types";
import { useApi } from "@/lib/useApi";
import { useSubmit } from "@/lib/useSubmit";
import { careMessages } from "./careMessages";
import { CatPicture } from "./CatArt";
import { catMessages } from "./messages";
import { activities, catLink, catNamePattern, daysUntil, maxCatName, priceOf } from "./rules";
import { usePay } from "./usePay";

/** A person's own cats, for their dashboard. */
export function MyCats() {
  const t = useMessages(careMessages);
  const { data: cats, error, reload } = useApi<MyCat[]>("/me/cats");
  const { data: shop } = useApi<CatShop>("/cats/shop");
  const [open, setOpen] = useState<{ cat: MyCat; what: "time" | "change" } | null>(null);
  const close = () => setOpen(null);
  if (error) return <LoadError error={error} retry={reload} />;
  if (!cats) return <Loading />;
  if (!cats.length) {
    return (
      <EmptyState title={t.noCats}>
        <ButtonLink href="/cats">{t.toShop}</ButtonLink>
      </EmptyState>
    );
  }
  return (
    <>
      <ul className="divide-y divide-line">
        {cats.map((cat) => (
          <CatRow key={cat.id} cat={cat} onOpen={(what) => setOpen({ cat, what })} />
        ))}
      </ul>
      <ButtonLink href="/cats" variant="plain" className="mt-4">
        {t.toShop}
      </ButtonLink>
      {open && shop && open.what === "time" && <TimeDialog cat={open.cat} shop={shop} onClose={close} />}
      {open && shop && open.what === "change" && <ChangeDialog cat={open.cat} shop={shop} onClose={close} onSaved={reload} />}
    </>
  );
}

function CatRow({ cat, onOpen }: { cat: MyCat; onOpen: (what: "time" | "change") => void }) {
  const t = useMessages(careMessages);
  const format = useFormat();
  const nameOf = usePlaceName();
  const left = daysUntil(cat.ends_at!);
  return (
    <li className="flex flex-wrap items-center gap-x-4 gap-y-2 py-4">
      <CatPicture breed={cat.breed} activity={left ? cat.activity : "sleep"} className={`h-16 w-20 rounded-lg bg-wash p-1 ${left ? "" : "opacity-60"}`} />
      <div className="min-w-0 flex-1">
        <strong className="block truncate">
          <bdi>{cat.name}</bdi>
        </strong>
        <span className="block text-sm text-muted">
          {nameOf(cat.neighborhood_slug)}
          {" · "}
          {left ? t.daysLeft(left, format.number(left)) : t.left(format.date(cat.ends_at!))}
        </span>
        {cat.hidden_reason !== null && (
          <span className="mt-1 block text-sm">
            <Badge tone="bad">{t.hidden}</Badge> {t.hiddenWhy(cat.hidden_reason)}
          </span>
        )}
      </div>
      <div className="flex flex-wrap gap-2">
        {left ? (
          <>
            <Button size="sm" aria-label={t.addTimeTo(cat.name)} onClick={() => onOpen("time")}>
              {t.addTime}
            </Button>
            <Button size="sm" variant="plain" aria-label={t.changeOf(cat.name)} onClick={() => onOpen("change")}>
              {t.change}
            </Button>
            <ButtonLink size="sm" variant="plain" aria-label={t.showOf(cat.name)} href={`/?place=${cat.neighborhood_slug}`}>
              {t.show}
            </ButtonLink>
          </>
        ) : (
          <ButtonLink size="sm" variant="plain" aria-label={t.againOf(cat.name)} href={catLink(cat)}>
            {t.again}
          </ButtonLink>
        )}
      </div>
    </li>
  );
}

function TimeDialog({ cat, shop, onClose }: { cat: MyCat; shop: CatShop; onClose: () => void }) {
  const t = useMessages(careMessages);
  const c = useMessages(catMessages);
  const format = useFormat();
  const errorText = useErrorText();
  const pay = usePay();
  const [days, setDays] = useState(shop.stays[0]!.days);
  const { busy, error, submit } = useSubmit(() => pay({ kind: "extend", cat_id: cat.id, days }));
  return (
    <Dialog title={t.addTimeTo(cat.name)} onClose={onClose}>
      <form onSubmit={submit} className="grid gap-4">
        <Choice
          legend={c.stay}
          options={shop.stays.map((stay) => ({
            value: stay.days,
            label: (
              <>
                <strong className="block">{c.days(format.number(stay.days))}</strong>
                <span className="block text-sm">{c.toman(format.number(priceOf(shop, cat.breed, stay.days)))}</span>
              </>
            ),
          }))}
          value={days}
          onChange={setDays}
        />
        <p className="text-muted">{t.addLead(format.date(cat.ends_at!))}</p>
        <FormError>{error ? errorText(error) : null}</FormError>
        <Button type="submit" disabled={busy}>
          {c.pay}
        </Button>
        <p className="text-sm text-muted">{c.payNote}</p>
      </form>
    </Dialog>
  );
}

function ChangeDialog({ cat, shop, onClose, onSaved }: { cat: MyCat; shop: CatShop; onClose: () => void; onSaved: () => void }) {
  const t = useMessages(careMessages);
  const c = useMessages(catMessages);
  const s = useMessages(shared);
  const format = useFormat();
  const locale = useLocale();
  const nameOf = usePlaceName();
  const toast = useToast();
  const errorText = useErrorText();
  const [name, setName] = useState(cat.name);
  const [slug, setSlug] = useState(cat.neighborhood_slug);
  const [activity, setActivity] = useState(cat.activity);
  const [anonymous, setAnonymous] = useState(cat.anonymous);
  const homes = shop.homes.map((home) => ({ ...home, name: nameOf(home.slug) })).sort((a, b) => a.name.localeCompare(b.name, locale));
  const wrong = !catNamePattern.test(name.trim());
  const { busy, error, submit } = useSubmit(async () => {
    if (wrong) return;
    await api.patch(`/cats/${cat.id}`, { name: name.trim(), neighborhood_slug: slug, activity, anonymous });
    toast(t.saved);
    onSaved();
    onClose();
  });
  return (
    <Dialog title={t.changeOf(cat.name)} onClose={onClose}>
      <form onSubmit={submit} noValidate className="grid gap-4">
        <TextField label={c.name} hint={c.nameHint} error={wrong && c.nameError} value={name} maxLength={maxCatName} autoComplete="off" onChange={(event) => setName(event.target.value)} />
        <SelectField label={c.place} value={slug} onChange={(event) => setSlug(event.target.value)}>
          {!homes.some((home) => home.slug === slug) && <option value={slug}>{nameOf(slug)}</option>}
          {homes.map((home) => (
            <option key={home.slug} value={home.slug} disabled={!home.free && home.slug !== cat.neighborhood_slug}>
              {home.slug === cat.neighborhood_slug ? home.name : `${home.name} (${home.free ? c.freeHere(home.free, format.number(home.free)) : c.full})`}
            </option>
          ))}
        </SelectField>
        <Choice legend={c.does} options={activities.map((value) => ({ value, label: c.activities[value] }))} value={activity} onChange={setActivity} />
        <Switch label={c.unnamed} checked={anonymous} onChange={setAnonymous} />
        <FormError>{error ? (error instanceof ApiError && error.code === "conflict" ? c.tooLate : errorText(error)) : null}</FormError>
        <Button type="submit" disabled={busy}>
          {s.save}
        </Button>
      </form>
    </Dialog>
  );
}
