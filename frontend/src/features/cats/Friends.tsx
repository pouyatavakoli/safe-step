"use client";

import Link from "next/link";
import { useState } from "react";
import { Avatar } from "@/components/Avatar";
import { BackButton } from "@/components/BackButton";
import { Button, ButtonLink } from "@/components/Button";
import { SelectField } from "@/components/Field";
import { Marked, SearchField } from "@/components/SearchField";
import { EmptyState } from "@/components/EmptyState";
import { Loading, LoadError } from "@/components/Status";
import { cityName, placeName, placePath } from "@/features/cities/cities";
import { cityMessages } from "@/features/cities/messages";
import { useCityName } from "@/features/cities/useCityName";
import { useFullPlaceName } from "@/features/map/usePlaceName";
import { useFormat, useMessages } from "@/lib/i18n/client";
import { matches } from "@/lib/text";
import type { Cat, CatBreed, CatFriends } from "@/lib/types";
import { useApi } from "@/lib/useApi";
import { useFilter } from "@/lib/useFilter";
import { careMessages } from "./careMessages";
import { CatPicture } from "./CatArt";
import { CatDialog, CatOwner } from "./CatCard";
import { catMessages } from "./messages";

/** The names of the home of a cat in every language, so that a search finds it in any of them. */
const homeNames = (cat: Cat) => (["en", "fa"] as const).flatMap((locale) => [placeName(cat, locale), cityName(cat.city_slug, locale)]);

/** Every cat on the map now, and the people who gave. */
export function Friends() {
  const t = useMessages(careMessages);
  const nameOf = useFullPlaceName();
  const c = useMessages(catMessages);
  const cityText = useMessages(cityMessages);
  const cityNameOf = useCityName();
  const format = useFormat();
  const [query, setQuery] = useFilter("q", "");
  const [breed, setBreed] = useFilter<CatBreed | "">("breed", "");
  const [city, setCity] = useFilter("city", "");
  const [met, setMet] = useState<Cat | null>(null);
  const { data, error, reload } = useApi<CatFriends>("/cats/friends");
  const breeds = [...new Set(data?.cats.map((cat) => cat.breed))];
  const cities = [...new Set(data?.cats.map((cat) => cat.city_slug))];
  const cats = data?.cats.filter((cat) => (!breed || cat.breed === breed) && (!city || cat.city_slug === city) && matches(query, cat.name, cat.owner?.display_name, c.breeds[cat.breed].name, ...homeNames(cat))) ?? [];
  const people = data?.people.filter((person) => matches(query, person.display_name)) ?? [];
  const filtered = Boolean(query.trim() || breed || city);
  return (
    <main id="main" className="page">
      <BackButton to="/cats" />
      <h1 className="text-3xl">{t.friends}</h1>
      <p className="mt-1 max-w-[60ch] text-lg text-muted">{t.friendsLead}</p>
      {error ? (
        <LoadError error={error} retry={reload} />
      ) : !data ? (
        <Loading />
      ) : (
        <>
          <div className="mt-6 grid grid-cols-2 gap-3 lg:grid-cols-[2fr_1fr_1fr]">
            <SearchField label={t.search} placeholder={t.searchShort} value={query} onChange={setQuery} className="self-end max-lg:col-span-2" />
            <SelectField label={t.breed} value={breed} onChange={(event) => setBreed(event.target.value as CatBreed | "")}>
              <option value="">{t.everyBreed}</option>
              {breeds.map((one) => (
                <option key={one} value={one}>
                  {c.breeds[one].name}
                </option>
              ))}
            </SelectField>
            <SelectField label={cityText.city} value={city} onChange={(event) => setCity(event.target.value)}>
              <option value="">{t.everyCity}</option>
              {cities.map((slug) => (
                <option key={slug} value={slug}>
                  {cityNameOf({ slug })}
                </option>
              ))}
            </SelectField>
          </div>
          <h2 className="mt-8 text-xl">{t.nowHere}</h2>
          <p role="status" className="text-[15px] text-muted">
            {t.found(cats.length, format.number(cats.length))}
          </p>
          {cats.length ? (
            <ul className="mt-3 grid grid-cols-2 gap-3 sm:gap-4 md:grid-cols-3 lg:grid-cols-4">
              {cats.map((cat) => (
                <li key={cat.id} className="card p-3 sm:p-4">
                  <button type="button" aria-label={t.meet(cat.name)} onClick={() => setMet(cat)} className="block w-full rounded-lg hover:bg-wash">
                    <CatPicture breed={cat.breed} activity={cat.activity} className="h-28 w-full" />
                  </button>
                  <strong className="mt-2 block truncate text-lg">
                    <bdi>
                      <Marked text={cat.name} query={query} />
                    </bdi>
                  </strong>
                  <Link href={placePath(cat)} className="link">
                    <Marked text={nameOf(cat)} query={query} />
                  </Link>
                  <p className="mt-1 text-sm text-muted">
                    <CatOwner cat={cat} />
                  </p>
                </li>
              ))}
            </ul>
          ) : (
            <EmptyState title={filtered ? t.noMatch : t.nobody}>
              {filtered && (
                <Button
                  variant="plain"
                  onClick={() => {
                    setQuery("");
                    setBreed("");
                    setCity("");
                  }}
                >
                  {t.showAll}
                </Button>
              )}
            </EmptyState>
          )}
          <ButtonLink href="/cats" className="mt-5">
            {t.toShop}
          </ButtonLink>
          {people.length > 0 && (
            <section className="mt-10">
              <h2 className="text-xl">{t.people}</h2>
              <p className="text-muted">{t.peopleLead}</p>
              <ul className="mt-3 flex flex-wrap gap-2.5">
                {people.map((person) => (
                  <li key={person.id}>
                    <Link href={`/users/${person.id}`} className="flex min-h-11 items-center gap-2.5 rounded-full border border-line bg-paper py-1 pe-4 ps-1.5 hover:border-teal">
                      <Avatar name={person.display_name} />
                      <bdi>
                        <Marked text={person.display_name} query={query} />
                      </bdi>
                    </Link>
                  </li>
                ))}
              </ul>
            </section>
          )}
        </>
      )}
      {met && <CatDialog cat={met} among={cats} onCat={setMet} onClose={() => setMet(null)} />}
    </main>
  );
}
