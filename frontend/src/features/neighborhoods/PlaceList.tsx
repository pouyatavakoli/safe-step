"use client";

import { LockClosedIcon } from "@heroicons/react/24/outline";
import Link from "next/link";
import { useMemo, useState } from "react";
import { Button } from "@/components/Button";
import { EmptyState } from "@/components/EmptyState";
import { SelectField, TextField } from "@/components/Field";
import { shared } from "@/components/messages";
import { Loading, LoadError } from "@/components/Status";
import { places, searchPlaces } from "@/features/map/city";
import { mapMessages } from "@/features/map/messages";
import { PlaceShape } from "@/features/map/PlaceShape";
import { usePlaceName } from "@/features/map/usePlaceName";
import { useFormat, useLocale, useMessages } from "@/lib/i18n/client";
import type { MapArea } from "@/lib/types";
import { useApi } from "@/lib/useApi";
import { listMessages } from "./listMessages";
import { placeMessages } from "./messages";
import { sortPlaces, type ListedPlace, type PlaceSort } from "./sortPlaces";

const step = 40;

/** All neighbourhoods as a list, for people who prefer names to a map. */
export function PlaceList() {
  const t = useMessages(listMessages);
  const s = useMessages(shared);
  const m = useMessages(mapMessages);
  const locale = useLocale();
  const format = useFormat();
  const nameOf = usePlaceName();
  const { data: areas, error, reload } = useApi<MapArea[]>("/cities/tehran/map");
  const [query, setQuery] = useState("");
  const [district, setDistrict] = useState("");
  const [sort, setSort] = useState<PlaceSort>("overall");
  const [shown, setShown] = useState(step);

  const rows = useMemo(() => {
    const areaOf = new Map(areas?.map((area) => [area.slug, area]));
    const matching = (query.trim() ? searchPlaces(query) : places).filter((place) => !district || place.district === Number(district));
    return sortPlaces(matching.map((place) => ({ place, name: nameOf(place.slug), area: areaOf.get(place.slug) })), sort, locale);
  }, [areas, query, district, sort, locale, nameOf]);
  const districts = [...new Set(places.map((place) => place.district))].sort((a, b) => a - b);
  // A new search starts at the top again.
  const change = <T,>(set: (value: T) => void) => (value: T) => {
    set(value);
    setShown(step);
  };

  return (
    <main id="main" className="page">
      <h1 className="text-3xl">{t.title}</h1>
      <p className="mt-1 text-lg text-muted">{t.lead}</p>
      <div className="mt-6 grid gap-3 sm:grid-cols-2 lg:grid-cols-[2fr_1fr_1fr]">
        <div className="sm:max-lg:col-span-2">
          <TextField label={m.search} type="search" value={query} onChange={(event) => change(setQuery)(event.target.value)} />
        </div>
        <SelectField label={t.district} value={district} onChange={(event) => change(setDistrict)(event.target.value)}>
          <option value="">{t.everyDistrict}</option>
          {districts.map((number) => (
            <option key={number} value={number}>
              {m.district(format.number(number))}
            </option>
          ))}
        </SelectField>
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
            <ul className="mt-2 grid gap-2.5 md:grid-cols-2">
              {rows.slice(0, shown).map((row) => (
                <PlaceRow key={row.place.slug} {...row} sort={sort} />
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

function PlaceRow({ place, name, area, sort }: ListedPlace & { sort: PlaceSort }) {
  const t = useMessages(listMessages);
  const p = useMessages(placeMessages);
  const m = useMessages(mapMessages);
  const format = useFormat();
  const open = area?.status === "open";
  const score = area?.score;
  const value = score?.[sort === "name" || sort === "rating_count" ? "overall" : sort] ?? null;
  return (
    <li>
      <Link href={`/?place=${place.slug}`} className="flex min-h-18 items-center gap-4 rounded-xl border border-line bg-paper px-4 py-2.5 hover:border-teal">
        <PlaceShape slug={place.slug} className="h-11 w-14 shrink-0" />
        <span className="min-w-0">
          <strong className="block truncate">{name}</strong>{" "}
          <span className="block text-sm text-muted">
            {m.district(format.number(place.district))}
            {score && ` · ${p.ratings(score.rating_count, format.number(score.rating_count))}`}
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
