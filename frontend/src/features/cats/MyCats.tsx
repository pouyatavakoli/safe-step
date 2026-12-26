"use client";

import { useSearchParams } from "next/navigation";
import { ShareIcon } from "@heroicons/react/24/outline";
import { useEffect, useState } from "react";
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
import { useGate } from "@/components/useGate";
import { useShare } from "@/components/useShare";
import { catOnMap, samePlace } from "@/features/cities/cities";
import { useFullPlaceName, usePlaceName } from "@/features/map/usePlaceName";
import { api, ApiError } from "@/lib/api";
import { useFormat, useMessages } from "@/lib/i18n/client";
import { useSession } from "@/lib/session";
import type { CatShop, MyCat } from "@/lib/types";
import { useApi } from "@/lib/useApi";
import { useSubmit } from "@/lib/useSubmit";
import { contentMessages } from "@/features/content/messages";
import { careMessages } from "./careMessages";
import { CatPicture } from "./CatArt";
import { HomeOptions, homeKey, useHomes } from "./homes";
import { catMessages } from "./messages";
import { MyDonations } from "./MyDonations";
import { activities, catLink, catNamePattern, daysUntil, maxCatName, priceOf } from "./rules";
import { usePay } from "./usePay";

/** A person's own cats and donations, for their dashboard. */
export function MyCats() {
  return (
    <>
      <CatList />
      <MyDonations />
    </>
  );
}

function CatList() {
  const t = useMessages(careMessages);
  const { data: cats, error, reload } = useApi<MyCat[]>("/me/cats");
  const { data: shop, error: noPrices, reload: reloadShop } = useApi<CatShop>("/cats/shop");
  const gate = useGate();
  const banned = Boolean(useSession()?.ban);
  const [open, setOpen] = useState<{ cat: MyCat; what: "time" | "change" } | null>(null);
  // The window is here and the form is inside it, so the form tells whether it holds changes.
  const [unsent, setUnsent] = useState(false);
  // "Try again" after a payment names a cat and its days in the address.
  const query = useSearchParams();
  const [asked, setAsked] = useState(() => ({ id: query.get("cat"), days: Number(query.get("days")) }));
  const askedCat = cats?.find((cat) => String(cat.id) === asked.id && daysUntil(cat.ends_at!) > 0);
  const shown = open ?? (askedCat && !banned && { cat: askedCat, what: "time" as const });
  function close() {
    setOpen(null);
    setAsked({ id: null, days: 0 });
    const address = new URL(window.location.href);
    if (!address.searchParams.has("cat")) return;
    address.searchParams.delete("cat");
    address.searchParams.delete("days");
    window.history.replaceState(null, "", address.pathname + address.search);
  }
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
          <CatRow key={cat.id} cat={cat} onOpen={(what) => gate(() => setOpen({ cat, what }))} />
        ))}
      </ul>
      <ButtonLink href="/cats" variant="plain" className="mt-4">
        {t.toShop}
      </ButtonLink>
      {shown && (
        <Dialog title={(shown.what === "time" ? t.addTimeTo : t.changeOf)(shown.cat.name)} unsent={unsent} onClose={close}>
          {noPrices ? (
            <LoadError error={noPrices} retry={reloadShop} />
          ) : !shop ? (
            <Loading />
          ) : shown.what === "time" ? (
            <TimeForm cat={shown.cat} shop={shop} first={open ? undefined : asked.days} />
          ) : (
            <ChangeForm cat={shown.cat} shop={shop} onUnsent={setUnsent} onClose={close} onSaved={reload} />
          )}
        </Dialog>
      )}
    </>
  );
}

function CatRow({ cat, onOpen }: { cat: MyCat; onOpen: (what: "time" | "change") => void }) {
  const post = useMessages(contentMessages);
  const s = useMessages(shared);
  const t = useMessages(careMessages);
  const share = useShare();
  const format = useFormat();
  const nameOf = useFullPlaceName();
  const left = daysUntil(cat.ends_at!);
  const about = t.shareCat(cat.name, nameOf(cat));
  return (
    <li className="flex flex-wrap items-center gap-x-4 gap-y-2 py-4">
      <CatPicture breed={cat.breed} activity={left ? cat.activity : "sleep"} className={`h-16 w-20 rounded-lg bg-wash p-1 ${left ? "" : "opacity-60"}`} />
      <div className="min-w-0 flex-1">
        <strong className="block truncate">
          <bdi>{cat.name}</bdi>
        </strong>
        <span className="block text-sm text-muted">
          {nameOf(cat)}
          {" · "}
          {left ? t.daysLeft(left, format.number(left)) : t.left(format.date(cat.ends_at!))}
        </span>
        {cat.hidden_reason !== null && (
          <span className="mt-1 block text-sm">
            <Badge tone="bad">{t.hidden}</Badge> {t.hiddenWhy(post.reasons[cat.hidden_reason] ?? cat.hidden_reason)}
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
            {cat.hidden_reason === null && (
              <>
                <ButtonLink size="sm" variant="plain" aria-label={t.showOf(cat.name)} href={catOnMap(cat)}>
                  {t.show}
                </ButtonLink>
                <Button size="sm" variant="plain" aria-label={t.shareOf(cat.name)} onClick={() => void share(catOnMap(cat), about, about)}>
                  <ShareIcon className="size-4" />
                  {s.share}
                </Button>
              </>
            )}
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

function TimeForm({ cat, shop, first }: { cat: MyCat; shop: CatShop; /** The days to select. */ first?: number }) {
  const t = useMessages(careMessages);
  const c = useMessages(catMessages);
  const format = useFormat();
  const errorText = useErrorText();
  const pay = usePay();
  const [days, setDays] = useState((shop.stays.find((stay) => stay.days === first) ?? shop.stays[0]!).days);
  const { busy, error, submit } = useSubmit(() => pay({ kind: "extend", cat_id: cat.id, days }));
  return (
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
  );
}

function ChangeForm({ cat, shop, onUnsent, onClose, onSaved }: { cat: MyCat; shop: CatShop; onUnsent: (unsent: boolean) => void; onClose: () => void; onSaved: () => void }) {
  const t = useMessages(careMessages);
  const c = useMessages(catMessages);
  const s = useMessages(shared);
  const nameOf = usePlaceName();
  const toast = useToast();
  const errorText = useErrorText();
  const [name, setName] = useState(cat.name);
  const [homeId, setHomeId] = useState(homeKey(cat));
  const [activity, setActivity] = useState(cat.activity);
  const [anonymous, setAnonymous] = useState(cat.anonymous);
  const homes = useHomes(shop);
  // Its own neighbourhood may be locked by now. The cat can still stay there.
  const all = homes.some((one) => samePlace(one, cat)) ? homes : [{ ...cat, free: 0, name: nameOf(cat) }, ...homes];
  const wrong = !catNamePattern.test(name.trim());
  const changed = name.trim() !== cat.name || homeId !== homeKey(cat) || activity !== cat.activity || anonymous !== cat.anonymous;
  useEffect(() => {
    onUnsent(changed);
    return () => onUnsent(false);
  }, [changed, onUnsent]);
  const { busy, error, submit } = useSubmit(async () => {
    if (wrong) return;
    const { city_slug, neighborhood_slug } = all.find((one) => homeKey(one) === homeId)!;
    await api.patch(`/cats/${cat.id}`, { name: name.trim(), city_slug, neighborhood_slug, activity, anonymous });
    toast(t.saved);
    onSaved();
    onClose();
  });
  return (
    <form onSubmit={submit} noValidate className="grid gap-4">
      <TextField label={c.name} hint={c.nameHint} error={wrong && c.nameError} value={name} maxLength={maxCatName} autoComplete="off" onChange={(event) => setName(event.target.value)} />
      <SelectField label={c.place} value={homeId} onChange={(event) => setHomeId(event.target.value)}>
        <HomeOptions homes={all} now={cat} />
      </SelectField>
      <Choice legend={c.does} options={activities.map((value) => ({ value, label: c.activities[value] }))} value={activity} onChange={setActivity} />
      <Switch label={c.unnamed} checked={anonymous} onChange={setAnonymous} />
      <FormError>{error ? (error instanceof ApiError && error.code === "conflict" ? c.tooLate : errorText(error)) : null}</FormError>
      <Button type="submit" disabled={busy}>
        {s.save}
      </Button>
    </form>
  );
}
