"use client";

import { LockOpenIcon, MoonIcon, SignalSlashIcon, SunIcon } from "@heroicons/react/24/outline";
import dynamic from "next/dynamic";
import { useCallback, useEffect, useMemo, useState, useSyncExternalStore } from "react";
import { ButtonLink } from "@/components/Button";
import { Dialog } from "@/components/Dialog";
import { EmptyState } from "@/components/EmptyState";
import { Loading, LoadError } from "@/components/Status";
import { halfSheet } from "@/components/Sheet";
import { around } from "@/components/Steps";
import { useToast } from "@/components/Toast";
import { ApiError } from "@/lib/api";
import { careMessages } from "@/features/cats/careMessages";
import { CatDialog } from "@/features/cats/CatCard";
import { hasMap, rememberCity } from "@/features/cities/cities";
import { CityMenu } from "@/features/cities/CityMenu";
import { useCity } from "@/features/cities/useCity";
import { useCityName } from "@/features/cities/useCityName";
import { hereStore } from "@/features/location/locate";
import { LocateButton } from "@/features/location/LocateButton";
import { PlacePanel } from "@/features/neighborhoods/PlacePanel";
import { keepOpened } from "@/features/pwa/cities";
import { pwaMessages } from "@/features/pwa/messages";
import { useSavedAt } from "@/lib/saved";
import { usePhone } from "@/lib/useMediaQuery";
import { useLocale, useFormat, useMessages } from "@/lib/i18n/client";
import type { Cat, MapArea } from "@/lib/types";
import { can } from "@/lib/access";
import { useSession } from "@/lib/session";
import { useApi } from "@/lib/useApi";
import { useFilter } from "@/lib/useFilter";
import { Board } from "./Board";
import { mapMessages, type Time } from "./messages";
import { usePlaceName } from "./usePlaceName";
import { showPlace, useSelectedPlace } from "./useSelectedPlace";
import { mapButton, ZoomButtons } from "./ZoomButtons";

// Visitors never load what only admins need.
const EditCard = dynamic(() => import("@/features/admin/MapAdmin").then((module) => module.EditCard));
const PanelStatus = dynamic(() => import("@/features/admin/MapAdmin").then((module) => module.PanelStatus));

const noCats: Cat[] = [];
const box = "rounded-xl border border-line bg-paper";
const control =
  "flex min-h-11 min-w-11 items-center justify-center gap-2 rounded-lg px-2.5 font-semibold hover:bg-wash aria-pressed:bg-ink aria-pressed:text-white";

export function MapView({ city: slug, name }: { city: string; /** The name of the city in the API. */ name?: string }) {
  const t = useMessages(mapMessages);
  const { data: areas, error, reload, refresh } = useApi<MapArea[]>(`/cities/${slug}/map`);
  const city = useCity(slug, areas);
  const cityName = useCityName()({ slug, name });
  const nameOf = usePlaceName();
  const locale = useLocale();
  const pwa = useMessages(pwaMessages);
  const format = useFormat();
  const toast = useToast();
  const [time, setTime] = useState<Time>("day");
  const place = useSelectedPlace(city);
  const phone = usePhone();

  // Without cats the map still works, so a failure here stays quiet.
  const { data: loadedCats } = useApi<Cat[]>(`/cities/${slug}/cats`);
  const cats = loadedCats ?? noCats;
  const here = useSyncExternalStore(hereStore.subscribe, hereStore.get, () => null);
  const [metId, setMetId] = useFilter("cat", "");
  const met = cats.find((cat) => String(cat.id) === metId);
  const setMet = (cat: Cat | null) => setMetId(cat ? String(cat.id) : "");
  const manager = can(useSession(), "neighborhoods.manage", slug);
  const [wantsEdit, setEdit] = useState(false);
  const [picked, setPicked] = useState<string | null>(null);
  const editing = manager && wantsEdit;

  function toggleEditing() {
    setEdit(!editing);
    setPicked(null);
    // The panel would cover the tiles and the card.
    if (!editing && place) showPlace(slug, null);
  }

  const savedAt = useSavedAt(`/cities/${slug}/map`);

  useEffect(() => {
    rememberCity(slug);
  }, [slug]);

  const ready = areas !== undefined && !savedAt;
  useEffect(() => {
    if (!ready) return;
    // First the map, then the copy for later.
    const timer = setTimeout(() => void keepOpened(slug, locale).catch(() => {}), 2500);
    return () => clearTimeout(timer);
  }, [ready, slug, locale]);

  const nameOfPlace = useCallback((place: string) => nameOf({ city_slug: slug, neighborhood_slug: place, neighborhood_name: areas?.find((area) => area.slug === place)?.name }), [nameOf, slug, areas]);
  function choose(place: string, open: boolean) {
    if (editing) setPicked(place);
    else if (open) showPlace(slug, place);
    else toast(t.locked(nameOfPlace(place)));
  }

  // By name, like the list of neighbourhoods. A locked place steps to the open ones around its name.
  const steps = useMemo(() => {
    if (!areas || !place) return null;
    const named = (slugOf: string) => ({ slug: slugOf, name: nameOfPlace(slugOf) });
    const list = [...new Set([place.slug, ...areas.filter((area) => area.status === "open").map((area) => area.slug)])].map(named).sort((a, b) => a.name.localeCompare(b.name, locale));
    const sides = around(list, list.findIndex((one) => one.slug === place.slug));
    const step = ({ slug: to, name }: { slug: string; name: string }) => ({ name, go: () => showPlace(slug, to, { step: true }) });
    return sides && { previous: step(sides[0]), next: step(sides[1]) };
  }, [areas, place, slug, nameOfPlace, locale]);

  if (!areas?.length) {
    return (
      <div className={error ? "page" : "h-full"}>
        {!error && !areas ? (
          <Loading fill />
        ) : !error || (error instanceof ApiError && error.code === "not_found") ? (
          <EmptyState title={t.closed(cityName)}>
            <ButtonLink href="/cities">{t.otherCities}</ButtonLink>
          </EmptyState>
        ) : (
          <LoadError error={error} retry={reload} />
        )}
      </div>
    );
  }

  // Beside an open sheet there is little map left, so the buttons shrink to their icons.
  const small = place ? "max-md:sr-only" : "";
  const area = areas.find((one) => one.slug === place?.slug);
  return (
    <div className="relative flex h-full">
      {place && !editing && <PlacePanel city={city} place={place} time={time} locked={area?.status !== "open"} areas={areas} admin={manager && area && <PanelStatus key={area.id} city={slug} area={area} onChanged={reload} />} onClose={() => showPlace(slug, null)} onChanged={refresh} cats={cats} onCat={setMet} steps={steps} />}
      {met && <CatDialog cat={met} among={cats} onCat={setMet} onClose={() => setMet(null)} />}
      {loadedCats && metId && !met && <CatNotHere onClose={() => setMet(null)} />}
      <div className="relative min-w-0 flex-1">
        <Board
          city={city}
          areas={areas}
          cats={cats}
          onCat={editing ? undefined : setMet}
          editing={editing}
          here={here?.city === slug ? here.at : null}
          label={t.board(cityName)}
          time={time}
          selected={editing ? picked : (place?.slug ?? null)}
          onChoose={choose}
          covered={place && !editing && phone ? halfSheet : 0}
          controls={(camera) => (
            <>
              <div className="absolute start-3 top-3 z-10 md:start-5 md:top-5">
                <CityMenu city={slug} name={name} />
              </div>
              {savedAt && (
                <p role="status" className="absolute end-3 top-3 z-10 flex min-h-11 max-w-[calc(100%-164px)] items-center gap-2 rounded-xl border border-sun bg-paper px-3 py-1.5 text-sm leading-snug md:end-5 md:top-5">
                  <SignalSlashIcon className="size-5 shrink-0" />
                  <span>
                    <strong>{pwa.savedScores(format.date(savedAt))}</strong> <span className="max-md:hidden">{pwa.savedLead}</span>
                  </span>
                </p>
              )}
              {editing ? <EditCard city={slug} area={areas.find((one) => one.slug === picked)} onChanged={reload} onDone={toggleEditing} /> : <Legend time={time} hidden={place !== null} />}
              {!editing && !hasMap(slug) && (
                <p className={`absolute start-3 max-w-[calc(100%-24px)] px-3.5 py-2 text-sm text-muted max-md:top-[124px] md:start-5 md:top-[76px] [@media(max-height:480px)]:hidden ${box} ${place ? "max-md:hidden" : ""}`}>{t.tiles}</p>
              )}
              <div className="absolute bottom-[calc(var(--covered)+28px)] end-3 flex flex-wrap items-end justify-end gap-2 md:end-5">
                <div role="group" aria-label={t.time} className={`flex p-1 ${box}`}>
                  <button type="button" aria-pressed={time === "day"} onClick={() => setTime("day")} className={control}>
                    <SunIcon className="size-5" />
                    <span className={small}>{t.day}</span>
                  </button>
                  <button type="button" aria-pressed={time === "night"} onClick={() => setTime("night")} className={control}>
                    <MoonIcon className="size-5" />
                    <span className={small}>{t.night}</span>
                  </button>
                </div>
                <ZoomButtons camera={camera}>
                  {manager && (
                    <button type="button" aria-label={t.edit} title={t.edit} aria-pressed={editing} onClick={toggleEditing} className={`${mapButton} aria-pressed:bg-ink aria-pressed:text-white`}>
                      <LockOpenIcon className="size-5" />
                    </button>
                  )}
                  <LocateButton city={slug} className={mapButton} />
                </ZoomButtons>
              </div>
            </>
          )}
        />
      </div>
    </div>
  );
}

/** The same for a cat that left, one that is hidden and one that never existed, so nobody learns what an admin did. */
function CatNotHere({ onClose }: { onClose: () => void }) {
  const t = useMessages(careMessages);
  return (
    <Dialog title={t.notHere} onClose={onClose}>
      <p>{t.notHereLead}</p>
      <div className="mt-5 flex flex-wrap gap-2">
        <ButtonLink href="/cats/friends">{t.seeAll}</ButtonLink>
        <ButtonLink href="/cats" variant="plain">
          {t.toShop}
        </ButtonLink>
      </div>
    </Dialog>
  );
}

function Legend({ time, hidden }: { time: Time; hidden: boolean }) {
  const t = useMessages(mapMessages);
  const format = useFormat();
  return (
    <div
      className={`absolute start-3 flex items-center gap-5 px-3.5 py-2 text-sm text-muted max-md:top-[68px] md:bottom-7 md:start-5 [@media(max-height:480px)]:max-md:hidden ${box} ${hidden ? "max-xl:hidden" : ""}`}
    >
      <span className="flex items-center gap-2">
        <svg viewBox="-13 -13 26 28" className="h-7 w-6" aria-hidden="true">
          <circle cy="2" r="12" fill="var(--token-rim)" />
          <circle r="12" fill="var(--token-face)" />
          <text y="4.5" textAnchor="middle" fontSize="13" fontFamily="var(--font-display)" fill="var(--color-ink)">
            {format.score(4.2)}
          </text>
        </svg>
        {t.legend[time]}
      </span>
      <span className="flex items-center gap-2 max-lg:hidden">
        <svg viewBox="0 0 26 8" className="h-2 w-6" fill="var(--color-accent)" aria-hidden="true">
          {[3, 8, 13, 18, 23].map((x) => (
            <circle key={x} cx={x} cy="4" r="2" />
          ))}
        </svg>
        {t.dots}
      </span>
    </div>
  );
}
