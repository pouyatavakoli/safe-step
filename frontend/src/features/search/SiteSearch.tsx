"use client";

import { ArrowRightIcon, BuildingOffice2Icon, ClockIcon, HeartIcon, LockClosedIcon, MapPinIcon, TrashIcon } from "@heroicons/react/24/outline";
import { usePathname, useRouter } from "next/navigation";
import { useEffect, useId, useRef, useState, type KeyboardEvent, type ReactNode } from "react";
import { Marked, SearchField } from "@/components/SearchField";
import { citiesByName, cityName, cityOnMap, cityPath, hasMap, knownCities, placeName, placePath, searchPlaces } from "@/features/cities/cities";
import { showPlace } from "@/features/map/useSelectedPlace";
import { api } from "@/lib/api";
import { useFormat, useLocale, useMessages } from "@/lib/i18n/client";
import { matches } from "@/lib/text";
import type { CatFriends, City, MapArea } from "@/lib/types";
import { useApi } from "@/lib/useApi";
import { searchMessages } from "./messages";
import { hitKey, readRecent, remember, saveRecent, type Hit } from "./recent";

const most = { cities: 3, places: 6, cats: 4 };
type Row = { key: string; run: () => void; icon: ReactNode; text: ReactNode; note?: ReactNode };
type Group = { title: string; rows: Row[] };

/** The open neighbourhoods of every open city as "city/place", each with the name that the API stores. */
function useOpenPlaces(cities: readonly City[] | undefined) {
  const [open, setOpen] = useState<ReadonlyMap<string, string | undefined> | null>(null);
  useEffect(() => {
    if (!cities) return;
    let left = false;
    const openCities = cities.filter((city) => city.status === "open");
    void Promise.all(openCities.map(({ slug }) => api.get<MapArea[]>(`/cities/${slug}/map`).then((areas) => areas.filter((area) => area.status === "open").map((area) => [`${slug}/${area.slug}`, area.name] as const), () => []))).then((lists) => {
      if (!left) setOpen(new Map(lists.flat()));
    });
    return () => {
      left = true;
    };
  }, [cities]);
  return open;
}

/** Neighbourhoods of cities without a map. The site knows their names only from the API. */
function searchAdded(query: string, places: ReadonlyMap<string, string | undefined>) {
  return [...places].flatMap(([key, name]) => {
    const [city, slug] = key.split("/") as [string, string];
    return !hasMap(city) && matches(query, placeName({ city_slug: city, neighborhood_slug: slug, neighborhood_name: name }, "en")) ? [{ city, slug }] : [];
  });
}

/** The search in the header of every page: neighbourhoods and cats in all cities, and the cities themselves. */
export function SiteSearch() {
  const t = useMessages(searchMessages);
  const format = useFormat();
  const locale = useLocale();
  const router = useRouter();
  const here = cityOnMap(usePathname());
  const id = useId();
  const [query, setQuery] = useState("");
  const [used, setUsed] = useState(false);
  const [open, setOpen] = useState(false);
  const [active, setActive] = useState(0);
  const [recent, setRecent] = useState<Hit[]>([]);
  const { data: cities } = useApi<City[]>(used ? "/cities" : null);
  const openPlaces = useOpenPlaces(cities);
  const { data: friends } = useApi<CatFriends>(used ? "/cats/friends" : null);

  // On a slow phone people type before the page is ready. This picks up what they wrote.
  const input = useRef<HTMLInputElement>(null);
  useEffect(() => {
    const field = input.current!;
    if (!field.value) return;
    setQuery(field.value);
    setUsed(true);
    setOpen(document.activeElement === field);
  }, []);

  /** Empties the field and puts the keyboard of a phone away. */
  function leave() {
    setQuery("");
    setOpen(false);
    setActive(0);
    if (document.activeElement instanceof HTMLElement) document.activeElement.blur();
  }
  function go(path: string) {
    leave();
    router.push(path);
  }
  function openHit(hit: Hit) {
    remember(hit);
    if (hit.kind === "city") return go(cityPath(hit.city));
    if (hit.city !== here) return go(placePath({ city_slug: hit.city, neighborhood_slug: hit.place }));
    leave();
    showPlace(hit.city, hit.place);
  }

  const cityOpen = (slug: string) => cities?.find((city) => city.slug === slug)?.status === "open";
  const lock = (
    <span className="flex items-center gap-1.5">
      <LockClosedIcon className="size-4" />
      <span className="sr-only">{t.locked}</span>
    </span>
  );
  const nameOfCity = (slug: string) => cityName(slug, locale, cities?.find((city) => city.slug === slug)?.name);
  const nameOfPlace = (city: string, place: string) => placeName({ city_slug: city, neighborhood_slug: place, neighborhood_name: openPlaces?.get(`${city}/${place}`) }, locale);
  const nameOf = (hit: Hit) => (hit.kind === "city" ? nameOfCity(hit.city) : hit.kind === "cat" ? hit.name : nameOfPlace(hit.city, hit.place));
  const row = (hit: Hit, old = false): Row => {
    const Icon = old ? ClockIcon : { city: BuildingOffice2Icon, place: MapPinIcon, cat: HeartIcon }[hit.kind];
    const isShut = hit.kind === "city" ? cities && !cityOpen(hit.city) : openPlaces && !openPlaces.has(`${hit.city}/${hit.place}`);
    return {
      key: hitKey(hit),
      run: () => openHit(hit),
      icon: <Icon className="size-5 shrink-0 text-muted" />,
      text: <bdi>{old ? nameOf(hit) : <Marked text={nameOf(hit)} query={query} />}</bdi>,
      note: (
        <>
          {hit.kind === "place" && nameOfCity(hit.city)}
          {hit.kind === "cat" && t.in(nameOfPlace(hit.city, hit.place), nameOfCity(hit.city))}
          {isShut && lock}
        </>
      ),
    };
  };

  const typed = query.trim();
  const groups: Group[] = [];
  if (typed) {
    const foundCities = citiesByName(typed, cities ?? knownCities);
    const all = [...searchPlaces(typed), ...searchAdded(typed, openPlaces ?? new Map())];
    // The city on the screen first, and places that people can read about before the others.
    const weight = ({ city, slug }: { city: string; slug: string }) => (city === here ? 2 : 0) + (openPlaces?.has(`${city}/${slug}`) ? 1 : 0);
    const places = [...all].sort((a, b) => weight(b) - weight(a));
    const cats = (friends?.cats ?? []).filter((cat) => matches(typed, cat.name, cat.owner?.display_name));
    if (foundCities.length) groups.push({ title: t.cities, rows: foundCities.slice(0, most.cities).map((city) => row({ kind: "city", city })) });
    if (places.length) {
      const rows = places.slice(0, most.places).map(({ city, slug }) => row({ kind: "place", city, place: slug }));
      if (places.length > most.places) {
        const city = places[0]!.city;
        const count = places.filter((place) => place.city === city).length;
        rows.push({ key: "all", run: () => go(`/neighborhoods?city=${city}&q=${encodeURIComponent(typed)}`), icon: <ArrowRightIcon className="size-5 shrink-0 text-muted rtl:-scale-x-100" />, text: <span className="font-semibold">{t.all(format.number(count), nameOfCity(city))}</span> });
      }
      groups.push({ title: t.places, rows });
    }
    if (cats.length) groups.push({ title: t.cats, rows: cats.slice(0, most.cats).map((cat) => row({ kind: "cat", name: cat.name, city: cat.city_slug, place: cat.neighborhood_slug })) });
  } else if (recent.length) {
    const clear = () => {
      saveRecent([]);
      setRecent([]);
    };
    groups.push({ title: t.recent, rows: [...recent.map((hit) => row(hit, true)), { key: "clear", run: clear, icon: <TrashIcon className="size-5 shrink-0 text-muted" />, text: t.clearRecent }] });
  }
  const rows = groups.flatMap((group) => group.rows);
  const shown = open && (typed !== "" || rows.length > 0);
  const chosen = Math.min(active, rows.length - 1);
  const idOf = (i: number) => `${id}-${i}`;
  const list = useRef<HTMLDivElement>(null);
  useEffect(() => {
    if (shown) list.current?.querySelector("[aria-selected=true]")?.scrollIntoView?.({ block: "nearest" });
  }, [chosen, shown]);

  function keyDown(event: KeyboardEvent) {
    if (event.key === "Escape") setOpen(false);
    if (event.key === "Enter" && shown && rows[chosen]) {
      event.preventDefault();
      rows[chosen].run();
    }
    if ((event.key === "ArrowDown" || event.key === "ArrowUp") && rows.length) {
      event.preventDefault();
      setOpen(true);
      setActive((chosen + (event.key === "ArrowDown" ? 1 : -1) + rows.length) % rows.length);
    }
  }

  let index = -1;
  return (
    <div role="search" className="relative min-w-0 flex-1 md:max-w-sm">
      <SearchField
        inputRef={input}
        label={t.label}
        placeholder={t.short}
        value={query}
        onChange={(text) => {
          setQuery(text);
          setActive(0);
          setOpen(true);
        }}
        role="combobox"
        aria-expanded={shown}
        aria-controls={`${id}-list`}
        aria-autocomplete="list"
        aria-activedescendant={shown && rows[chosen] ? idOf(chosen) : undefined}
        onFocus={() => {
          setUsed(true);
          setRecent(readRecent());
          setOpen(true);
        }}
        onBlur={() => setOpen(false)}
        onKeyDown={keyDown}
      />
      <div
        // Keeps the focus in the field, so the list is still there when the click arrives.
        onPointerDown={(event) => event.preventDefault()}
        hidden={!shown}
        className="absolute inset-x-0 top-full z-40 mt-2 max-h-[min(28rem,60dvh)] overflow-auto overscroll-contain rounded-xl border border-line bg-paper p-1.5 shadow-lg max-md:fixed max-md:inset-x-3 max-md:top-(--head)"
      >
        <div ref={list} id={`${id}-list`} role="listbox" aria-label={t.label}>
          {groups.map((group) => (
            <div key={group.title} role="group" aria-label={group.title}>
              <p aria-hidden="true" className="px-3 pb-1 pt-2 text-sm font-semibold text-muted">
                {group.title}
              </p>
              {group.rows.map((item) => {
                const at = ++index;
                return (
                  <div
                    key={item.key}
                    id={idOf(at)}
                    role="option"
                    aria-selected={at === chosen}
                    onClick={item.run}
                    onPointerMove={() => at !== chosen && setActive(at)}
                    className="flex min-h-11 cursor-pointer items-center gap-2.5 rounded-lg px-3 py-1.5 aria-selected:bg-wash"
                  >
                    {item.icon}
                    <span className="min-w-0">{item.text}</span>
                    <span className="ms-auto flex shrink-0 items-center gap-2 text-end text-sm text-muted">{item.note}</span>
                  </div>
                );
              })}
            </div>
          ))}
        </div>
        {typed && !rows.length && (
          <div className="px-3 py-3">
            <p className="font-semibold">{t.none(typed)}</p>
            <p className="text-muted">{t.try}</p>
          </div>
        )}
      </div>
      <p role="status" className="sr-only">
        {shown && typed && (rows.length ? t.found(format.number(rows.length)) : t.none(typed))}
      </p>
    </div>
  );
}
