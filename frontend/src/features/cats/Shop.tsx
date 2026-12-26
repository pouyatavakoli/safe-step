"use client";

import { SparklesIcon } from "@heroicons/react/24/outline";
import Link from "next/link";
import { useRouter, useSearchParams } from "next/navigation";
import { useRef, useState } from "react";
import { Button, ButtonLink } from "@/components/Button";
import { Choice } from "@/components/Choice";
import { EmptyState } from "@/components/EmptyState";
import { SelectField, TextField } from "@/components/Field";
import { FormError } from "@/components/FormError";
import { SearchField } from "@/components/SearchField";
import { Loading, LoadError } from "@/components/Status";
import { Switch } from "@/components/Switch";
import { useErrorText } from "@/components/useErrorText";
import { useGate } from "@/components/useGate";
import { firstCity, samePlace } from "@/features/cities/cities";
import type { Land } from "@/features/map/city";
import { usePlaceName } from "@/features/map/usePlaceName";
import { ApiError } from "@/lib/api";
import { useFormat, useLocale, useMessages } from "@/lib/i18n/client";
import type { CatActivity, CatBreed, CatShop, PlaceRef } from "@/lib/types";
import { useApi } from "@/lib/useApi";
import { useSubmit } from "@/lib/useSubmit";
import { careMessages } from "./careMessages";
import { CatPicture } from "./CatArt";
import { CatScene } from "./CatScene";
import { HomeOptions, homeKey, useHomes } from "./homes";
import { catMessages, nameIdeas } from "./messages";
import { activities, catLink, catNamePattern, maxCatName, priceOf } from "./rules";
import { usePay } from "./usePay";

export function Shop() {
  const care = useMessages(careMessages);
  const t = useMessages(catMessages);
  const { data: shop, error, reload } = useApi<CatShop>("/cats/shop");
  return (
    <main id="main" className="page">
      <Hero />
      <FindCat />
      {error ? (
        <LoadError error={error} retry={reload} />
      ) : !shop ? (
        <Loading />
      ) : shop.homes.length ? (
        <Maker shop={shop} reload={reload} />
      ) : (
        <EmptyState title={t.noHomes}>
          <ButtonLink href="/cats/give">{t.justGive}</ButtonLink>
        </EmptyState>
      )}
      <section className="mt-12 grid items-start gap-5 md:grid-cols-2">
        <div>
          <h2 className="text-xl">{t.goodToKnow}</h2>
          <ul className="mt-2 list-disc space-y-1.5 ps-5 text-muted">
            {t.facts.map((fact) => (
              <li key={fact}>{fact}</li>
            ))}
          </ul>
        </div>
        <div className="card">
          <p className="font-semibold">{t.justGiveText}</p>
          <ButtonLink href="/cats/give" variant="plain" className="mt-3">
            {t.justGive}
          </ButtonLink>
          <Link href="/cats/friends" className="link mt-4 flex min-h-11 items-center">
            {care.friendsLink}
          </Link>
        </div>
      </section>
    </main>
  );
}

/** Finds the cat of a friend, or somebody who gave. The results have their own page. */
function FindCat() {
  const t = useMessages(careMessages);
  const router = useRouter();
  const [query, setQuery] = useState("");
  return (
    <form
      role="search"
      className="mt-6"
      onSubmit={(event) => {
        event.preventDefault();
        router.push(`/cats/friends${query.trim() ? `?q=${encodeURIComponent(query.trim())}` : ""}`);
      }}
    >
      <h2 className="text-lg">{t.findOne}</h2>
      <div className="mt-2 flex max-w-xl gap-2">
        <SearchField label={t.search} placeholder={t.searchShort} value={query} onChange={setQuery} className="flex-1" />
        <Button type="submit" variant="plain">
          {t.find}
        </Button>
      </div>
    </form>
  );
}

function Hero() {
  const t = useMessages(catMessages);
  return (
    <header className="overflow-hidden rounded-2xl bg-teal text-white">
      <div className="px-5 pt-7 md:px-10 md:pt-10">
        <h1 className="font-display text-3xl font-normal leading-tight min-[360px]:text-4xl md:text-5xl">{t.title}</h1>
        <p className="mt-3 max-w-[58ch] text-lg">{t.lead}</p>
      </div>
      <div className="cat-parade" dir="ltr">
        <CatPicture breed="griffin" activity="walk" className="max-md:hidden" />
        <CatPicture breed="lion" activity="walk" />
        <CatPicture breed="lotus" activity="walk" />
        <CatPicture breed="gardener" activity="play" className="max-md:hidden" />
        <CatPicture breed="immortal" activity="guard" />
      </div>
    </header>
  );
}

function Maker({ shop, reload }: { shop: CatShop; reload: () => void }) {
  const t = useMessages(catMessages);
  const format = useFormat();
  const locale = useLocale();
  const nameOf = usePlaceName();
  const gate = useGate();
  const pay = usePay();
  const errorText = useErrorText();
  const query = useSearchParams();
  const nameField = useRef<HTMLDivElement>(null);

  const homes = useHomes(shop);
  const free = homes.filter((home) => home.free > 0);
  const full = !free.length;
  const [breed, setBreed] = useState<CatBreed>(() => shop.cats.find((cat) => cat.breed === query.get("cat"))?.breed ?? "lion");
  const [name, setName] = useState(() => (query.get("name") ?? "").slice(0, maxCatName));
  const [homeId, setHomeId] = useState(() => {
    const asked = { city_slug: query.get("city") ?? firstCity, neighborhood_slug: query.get("place") ?? "" };
    return homeKey(free.find((one) => samePlace(one, asked)) ?? free.find((one) => one.city_slug === asked.city_slug) ?? free[0] ?? homes[0]!);
  });
  const home = homes.find((one) => homeKey(one) === homeId) ?? homes[0]!;
  const place: PlaceRef = { city_slug: home.city_slug, neighborhood_slug: home.neighborhood_slug };
  const [activity, setActivity] = useState<CatActivity>(() => activities.find((one) => one === query.get("does")) ?? "walk");
  const [days, setDays] = useState(() => shop.stays.find((stay) => stay.days === Number(query.get("days")))?.days ?? shop.stays[Math.min(1, shop.stays.length - 1)]!.days);
  const [anonymous, setAnonymous] = useState(query.get("unnamed") === "1");
  const [checked, setChecked] = useState(false);

  const nameOk = catNamePattern.test(name.trim());
  const placeOk = home.free > 0;
  const { busy, error, submit } = useSubmit(async () => {
    try {
      await pay({ kind: "cat", breed, name: name.trim(), ...place, activity, days, anonymous });
    } catch (problem) {
      if (problem instanceof ApiError && problem.code === "conflict") reload();
      throw problem;
    }
  });

  /** Keeps the choices in the address, so they survive a login and a payment that is cancelled. */
  function remember() {
    window.history.replaceState(null, "", catLink({ breed, name: name.trim(), ...place, activity, anonymous }, days));
  }

  function start() {
    setChecked(true);
    if (!nameOk || !placeOk) {
      nameField.current?.querySelector<HTMLElement>("[aria-invalid=true]")?.focus();
      if (!nameOk) nameField.current?.querySelector("input")?.focus();
      return;
    }
    remember();
    gate(() => void submit());
  }

  const leaves = new Date();
  leaves.setDate(leaves.getDate() + days);
  const shownName = name.trim() || t.noName;

  return (
    <form
      onSubmit={(event) => {
        event.preventDefault();
        if (!full) start();
      }}
      noValidate
    >
      {full && (
        <div className="mt-8 flex flex-wrap items-center gap-3 rounded-xl bg-warn-soft px-5 py-4 text-warn">
          <p className="flex-1 basis-64 font-semibold">{t.allFull}</p>
          <ButtonLink href="/cats/give" variant="plain">
            {t.justGive}
          </ButtonLink>
        </div>
      )}
      <fieldset className="mt-8">
        <legend className="text-2xl font-bold">{t.choose}</legend>
        <div className="mt-3 grid grid-cols-2 gap-2.5 sm:gap-4 lg:grid-cols-4">
          {shop.cats.map((cat) => (
            <label key={cat.breed} className="cat-card">
              <input type="radio" name="breed" checked={breed === cat.breed} onChange={() => setBreed(cat.breed)} className="absolute inset-0 cursor-pointer opacity-0" />
              <span className="cat-stage" style={{ background: `var(--${stages[cat.breed].land})` }}>
                <CatPicture breed={cat.breed} activity={stages[cat.breed].does} className="h-full w-full" />
              </span>
              <span className="block px-3 pb-3 pt-2.5">
                <strong className="block">{t.breeds[cat.breed].name}</strong>
                <span className="block text-sm text-muted">{t.fromPrice(format.number(cat.weekly_price))}</span>
              </span>
            </label>
          ))}
        </div>
        <p aria-live="polite" className="mt-4 max-w-[70ch] border-s-4 border-sun ps-4 text-lg">
          {t.breeds[breed].story}
        </p>
      </fieldset>

      <h2 className="mt-10 text-2xl">{t.makeYours}</h2>
      <div className="mt-3 grid items-start gap-6 lg:grid-cols-[minmax(0,1fr)_minmax(0,440px)]">
        <div className="lg:col-start-2 lg:row-start-1">
          <CatScene place={place} breed={breed} activity={activity} tag={shownName} label={t.preview(shownName, nameOf(place))} />
        </div>
        <div ref={nameField} className="card grid gap-5 lg:col-start-1 lg:row-span-2 lg:row-start-1">
          <div className="flex items-start gap-2">
            <div className="min-w-0 flex-1">
              <TextField label={t.name} hint={t.nameHint} error={checked && !nameOk && t.nameError} value={name} maxLength={maxCatName} autoComplete="off" onChange={(event) => setName(event.target.value)} />
            </div>
            <Button
              variant="plain"
              className="mt-[30px]"
              onClick={() => {
                const ideas = nameIdeas[locale];
                setName(ideas[(ideas.indexOf(name) + 1) % ideas.length]!);
              }}
            >
              <SparklesIcon className="size-5" />
              {t.suggest}
            </Button>
          </div>
          <SelectField label={t.place} error={checked && !placeOk && t.placeError} value={homeKey(home)} onChange={(event) => setHomeId(event.target.value)}>
            <HomeOptions homes={homes} />
          </SelectField>
          <Choice legend={t.does} options={activities.map((value) => ({ value, label: t.activities[value] }))} value={activity} onChange={setActivity} />
          <Choice
            legend={t.stay}
            options={shop.stays.map((stay) => ({
              value: stay.days,
              label: (
                <>
                  <strong className="block">{t.days(format.number(stay.days))}</strong>
                  <span className="block text-sm">{t.toman(format.number(priceOf(shop, breed, stay.days)))}</span>
                </>
              ),
            }))}
            value={days}
            onChange={setDays}
          />
          <div>
            <Switch label={t.unnamed} checked={anonymous} onChange={setAnonymous} />
            <p className="text-sm text-muted">{t.unnamedHint}</p>
          </div>
        </div>
        <div className="card lg:col-start-2 lg:row-start-2">
          <p className="flex items-baseline justify-between gap-3">
            <span className="font-semibold">{t.total}</span>
            <strong className="font-display text-3xl font-normal">{t.toman(format.number(priceOf(shop, breed, days)))}</strong>
          </p>
          <p className="mt-1 text-[15px] text-muted">
            {t.leaves(format.date(leaves.toISOString()))}. {t.once}
          </p>
          {!full && (
            <Button type="submit" disabled={busy} className="mt-4 w-full">
              {t.pay}
            </Button>
          )}
          <div className="mt-3 grid gap-3">
            <FormError>{error ? (error instanceof ApiError && error.code === "conflict" ? (full ? t.allFull : t.tooLate) : errorText(error)) : null}</FormError>
            <p className="text-sm text-muted">{t.payNote}</p>
          </div>
        </div>
      </div>
    </form>
  );
}

/** How each cat poses on its card, on a colour that suits it. */
const stages: Record<CatBreed, { land: Land; does: CatActivity }> = {
  lotus: { land: "forest", does: "groom" },
  lion: { land: "meadow", does: "walk" },
  griffin: { land: "wheat", does: "walk" },
  immortal: { land: "sand", does: "guard" },
  scribe: { land: "brick", does: "groom" },
  ibex: { land: "forest", does: "guard" },
  courier: { land: "sand", does: "walk" },
  gardener: { land: "meadow", does: "play" },
};
