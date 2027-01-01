"use client";

import { LockClosedIcon } from "@heroicons/react/24/outline";
import Link from "next/link";
import { Suspense, useMemo, useState } from "react";
import { Button } from "@/components/Button";
import { EmptyState } from "@/components/EmptyState";
import { SelectField } from "@/components/Field";
import { Marked, SearchField } from "@/components/SearchField";
import { shared } from "@/components/messages";
import { Loading, LoadError } from "@/components/Status";
import { firstCity, hasMap, placePath } from "@/features/cities/cities";
import { CityTabs } from "@/features/cities/CityTabs";
import { useCity } from "@/features/cities/useCity";
import { useCityName } from "@/features/cities/useCityName";
import { mapMessages } from "@/features/map/messages";
import { PlaceShape } from "@/features/map/PlaceShape";
import { usePlaceName } from "@/features/map/usePlaceName";
import { useFormat, useLocale, useMessages } from "@/lib/i18n/client";
import { enoughScore, knownScore } from "@/lib/score";
import type { City, MapArea } from "@/lib/types";
import { useApi } from "@/lib/useApi";
import { useFilter } from "@/lib/useFilter";
import { listMessages } from "./listMessages";
import { placeMessages } from "./messages";
import { sortPlaces, type ListedPlace, type PlaceSort } from "./sortPlaces";

const step = 40;

/** All neighbourhoods as a list, for people who prefer names to a map. */
export function PlaceList({ first }: { /** The city to start with. */ first: string }) {
  const [wanted, setCity] = useFilter("city", first);
  // Only the API knows the cities that an admin added.
  const { data: cities, error } = useApi<City[]>(hasMap(wanted) ? null : "/cities");
  const added = cities?.find((one) => one.slug === wanted);
  const waiting = <main id="main" className="page"><Loading /></main>;
  if (!hasMap(wanted) && !cities && !error) return waiting;
  const city = hasMap(wanted) || added ? wanted : hasMap(first) ? first : firstCity;
  return (
    <Suspense fallback={waiting}>
      <CityPlaces key={city} slug={city} stored={added?.name} onCity={setCity} />
    </Suspense>
  );
}

function CityPlaces({ slug, stored, onCity }: { slug: string; /** The name of the city in the API. */ stored?: string; onCity: (city: string) => void }) {
  const { data: areas, error, reload } = useApi<MapArea[]>(`/cities/${slug}/map`);
  const city = useCity(slug, areas);
  const cityName = useCityName()({ slug, name: stored });
  const t = useMessages(listMessages);
  const s = useMessages(shared);
  const m = useMessages(mapMessages);
  const locale = useLocale();
  const format = useFormat();
  const nameOf = usePlaceName();
  const [query, setQuery] = useFilter("q", "");
  const [district, setDistrict] = useFilter("district", "");
  const [wantedSort, setSort] = useFilter<PlaceSort>("sort", "overall");
  // An old link may name a score that is gone.
  const sort = Object.hasOwn(t.sorts, wantedSort) ? wantedSort : "overall";
  const [shown, setShown] = useState(step);

  const rows = useMemo(() => {
    const areaOf = new Map(areas?.map((area) => [area.slug, area]));
    const matching = (query.trim() ? city.search(query) : city.places).filter((place) => !district || place.district === Number(district));
    return sortPlaces(matching.map((place) => ({ place, name: nameOf({ city_slug: slug, neighborhood_slug: place.slug, neighborhood_name: place.en }), area: areaOf.get(place.slug) })), sort, locale);
  }, [areas, query, district, sort, locale, nameOf, city, slug]);
  // A new search starts at the top again.
  const change = <T,>(set: (value: T) => void) => (value: T) => {
    set(value);
    setShown(step);
  };

  return (
    <main id="main" className="page">
      <h1 className="text-3xl">{t.title}</h1>
      <p className="mt-1 text-lg text-muted">{t.lead(cityName)}</p>
      <CityTabs value={slug} onChange={onCity} />
      <div className={`mt-6 grid gap-3 min-[360px]:grid-cols-2 ${city.districts.length ? "lg:grid-cols-[2fr_1fr_1fr]" : "min-[360px]:max-lg:*:col-span-2 lg:grid-cols-[2fr_1fr]"}`}>
        <div className="self-end min-[360px]:max-lg:col-span-2">
          <SearchField label={m.search} value={query} onChange={change(setQuery)} />
        </div>
        {city.districts.length > 0 && <SelectField label={t.district} value={district} onChange={(event) => change(setDistrict)(event.target.value)}>
          <option value="">{t.everyDistrict}</option>
          {city.districts.map((number) => (
            <option key={number} value={number}>
              {m.district(format.number(number))}
            </option>
          ))}
        </SelectField>}
        <SelectField label={t.sort} value={sort} onChange={(event) => change(setSort)(event.target.value as PlaceSort)}>
          {Object.entries(t.sorts).map(([key, label]) => (
            <option key={key} value={key}>
              {label}
            </option>
          ))}
        </SelectField>
      </div>
      {error ? (
        <LoadError error={error} retry={reload} />
      ) : !areas ? (
        <Loading />
      ) : (
        <>
          <p role="status" className="mt-4 text-[15px] text-muted">
            {t.found(format.number(rows.length))}
          </p>
          {rows.length ? (
            <ul className="mt-2 grid grid-cols-1 gap-2.5 md:grid-cols-2">
              {rows.slice(0, shown).map((row) => (
                <PlaceRow key={row.place.slug} city={slug} {...row} sort={sort} query={query} />
              ))}
            </ul>
          ) : (
            <EmptyState title={t.none} />
          )}
          {rows.length > shown && (
            <Button variant="plain" className="mt-4 w-full" onClick={() => setShown(shown + step)}>
              {s.more}
            </Button>
          )}
        </>
      )}
    </main>
  );
}

function PlaceRow({ city, place, name, area, sort, query }: ListedPlace & { city: string; sort: PlaceSort; query: string }) {
  const t = useMessages(listMessages);
  const p = useMessages(placeMessages);
  const m = useMessages(mapMessages);
  const format = useFormat();
  const open = area?.status === "open";
  const score = knownScore(area?.score);
  const value = enoughScore(score, sort === "name" || sort === "review_count" ? "overall" : sort);
  return (
    <li>
      <Link href={placePath({ city_slug: city, neighborhood_slug: place.slug })} className="flex min-h-18 items-center gap-4 rounded-xl border border-line bg-paper px-4 py-2.5 hover:border-teal">
        <PlaceShape place={place} className="h-11 w-14 shrink-0" />
        <span className="min-w-0">
          <strong className="block">
            <Marked text={name} query={query} />
          </strong>{" "}
          <span className="block text-sm text-muted">
            {[place.district && m.district(format.number(place.district)), score && p.ratings(score.review_count, format.number(score.review_count))].filter(Boolean).join(" · ")}
          </span>
        </span>{" "}
        <span className="ms-auto shrink-0 text-end">
          {!open ? (
            <span className="flex items-center gap-1.5 text-sm text-muted">
              <LockClosedIcon className="size-4" />
              {m.notOpen}
            </span>
          ) : value === null ? (
            <span className="text-sm text-muted">{t.noScore}</span>
          ) : (
            <span className="font-display text-2xl">{format.score(value)}</span>
          )}
        </span>
      </Link>
    </li>
  );
}
