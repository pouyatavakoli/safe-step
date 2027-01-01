"use client";

import { LockClosedIcon, ShareIcon } from "@heroicons/react/24/outline";
import Link from "next/link";
import { useEffect, useRef, useState, type ReactNode } from "react";
import { Button } from "@/components/Button";
import { CloseButton } from "@/components/CloseButton";
import { Sheet } from "@/components/Sheet";
import { Steps, type Step } from "@/components/Steps";
import { Loading, LoadError } from "@/components/Status";
import { Tabs } from "@/components/Tabs";
import { shared } from "@/components/messages";
import { useShare } from "@/components/useShare";
import { useGate } from "@/components/useGate";
import { placeApi, placePath, samePlace } from "@/features/cities/cities";
import { CatsHere } from "@/features/cats/CatsHere";
import { contentMessages } from "@/features/content/messages";
import { PostList } from "@/features/content/PostList";
import type { CityMap, Landmark, Place } from "@/features/map/city";
import { landmarkPieces } from "@/features/map/landmarks";
import { mapMessages, type Time } from "@/features/map/messages";
import { useFullPlaceName } from "@/features/map/usePlaceName";
import { PlaceShape } from "@/features/map/PlaceShape";
import { SafetySummary } from "@/features/safety/SafetySummary";
import { useFormat, useLocale, useMessages } from "@/lib/i18n/client";
import type { Cat, MapArea, NeighborhoodDetail, PlaceRef } from "@/lib/types";
import { useApi } from "@/lib/useApi";
import { useFilter } from "@/lib/useFilter";
import { placeMessages } from "./messages";
import { nearbyOpen, type Nearby } from "./nearby";
import { RateDialog } from "./RateDialog";
import { ScoreTable } from "./ScoreTable";

type Props = { city: CityMap; place: Place; locked: boolean; /** Which score the map shows. */ time?: Time; onClose: () => void; /** Called when scores may have changed. */ onChanged: () => void; /** Every cat on the map. */ cats?: readonly Cat[]; onCat?: (cat: Cat) => void; /** The open neighbourhoods before and after this one. */ steps?: { previous: Step; next: Step } | null; /** Every neighbourhood with its status, to suggest open ones near a locked one. */ areas?: readonly MapArea[]; /** Above everything else, for admins. */ admin?: ReactNode };

export function PlacePanel({ city, place, locked, time, onClose, onChanged, cats = [], onCat = () => {}, steps = null, areas = [], admin }: Props) {
  const ref: PlaceRef = { city_slug: city.slug, neighborhood_slug: place.slug, neighborhood_name: place.en };
  const landmarks = <Landmarks list={city.landmarksIn(place.slug)} />;
  return (
    <Frame place={place} onClose={onClose} steps={steps}>
      {admin}
      {locked ? <Locked landmarks={landmarks} city={city.slug} nearby={nearbyOpen(city, place, areas)} /> : <Open key={place.slug} place={ref} time={time} onChanged={onChanged} landmarks={landmarks} cats={<CatsHere place={ref} cats={cats.filter((cat) => samePlace(cat, ref))} onCat={onCat} />} />}
    </Frame>
  );
}

function Frame({ place, onClose, steps, children }: { place: Place; onClose: () => void; steps: Props["steps"]; children: ReactNode }) {
  const t = useMessages(mapMessages);
  const format = useFormat();
  const fa = useLocale() === "fa";
  const name = fa ? place.fa : place.en;
  return (
    <Sheet
      label={name}
      page={place.slug}
      onClose={onClose}
      header={
        <header className="flex items-center gap-3.5 pe-2 ps-5 md:pt-4">
          <PlaceShape place={place} />
          <div className="min-w-0" aria-live="polite">
            <h2 className="text-xl">{name}</h2>
            <p className="text-sm text-muted">
              {place.fa !== place.en && <bdi lang={fa ? "en" : "fa"}>{fa ? place.en : place.fa}</bdi>}
              {place.district && ` · ${t.district(format.number(place.district))}`}
            </p>
          </div>
          <div className="ms-auto flex shrink-0 self-start">
            {steps && <Steps {...steps} />}
            <CloseButton onClick={onClose} />
          </div>
        </header>
      }
    >
      {children}
    </Sheet>
  );
}

function Locked({ landmarks, city, nearby }: { landmarks: ReactNode; city: string; nearby: Nearby[] }) {
  const t = useMessages(placeMessages);
  const format = useFormat();
  const fa = useLocale() === "fa";
  return (
    <div className="grid gap-6">
      <div className="flex gap-3 rounded-lg bg-wash p-4">
        <LockClosedIcon className="mt-0.5 size-5 shrink-0" />
        <div>
          <p className="font-semibold">{t.lockedTitle}</p>
          <p className="text-muted">{t.lockedLead}</p>
        </div>
      </div>
      {nearby.length > 0 && (
        <section>
          <h3 className="text-lg">{t.nearby}</h3>
          <ul className="mt-2 grid gap-2.5">
            {nearby.map(({ place, score, kilometres }) => (
              <li key={place.slug}>
                <Link href={placePath({ city_slug: city, neighborhood_slug: place.slug })} className="flex min-h-16 items-center gap-3.5 rounded-xl border border-line px-3.5 py-2 hover:border-teal">
                  <PlaceShape place={place} className="h-10 w-12 shrink-0" />
                  <span className="min-w-0">
                    <strong className="block truncate">{fa ? place.fa : place.en}</strong>{" "}
                    <span className="block text-sm text-muted">{t.away(format.score(kilometres))}</span>
                  </span>{" "}
                  {score !== null && (
                    <span className="ms-auto shrink-0 text-end">
                      <span className="block font-display text-xl leading-tight">{format.score(score)}</span>{" "}
                      <span className="block text-[13px] text-muted">{t.overall}</span>
                    </span>
                  )}
                </Link>
              </li>
            ))}
          </ul>
        </section>
      )}
      {landmarks}
    </div>
  );
}

/** The famous places on a tile, and stories about the oldest ones. */
function Landmarks({ list }: { list: readonly Landmark[] }) {
  const t = useMessages(placeMessages);
  const language = useLocale() === "fa" ? "fa" : "en";
  if (!list.length) return null;
  return (
    <section>
      <h3 className="text-lg">{t.landmarks}</h3>
      <ul className="mt-2 grid gap-2.5">
        {list.map((landmark) => (
          <li key={landmark.en} className="flex items-center gap-3.5 rounded-lg bg-wash p-3">
            <svg viewBox={landmark.kind === "milad" ? "-34 -64 68 66" : "-26 -34 52 44"} className="h-16 w-16 shrink-0" aria-hidden="true">
              {landmarkPieces[landmark.kind]}
            </svg>
            <div>
              <strong>{landmark[language]}</strong>
              {landmark.ancient && <p className="text-[15px] text-muted">{landmark.ancient[language]}</p>}
            </div>
          </li>
        ))}
      </ul>
    </section>
  );
}

function Open({ place, time, onChanged, cats, landmarks }: { place: PlaceRef; time?: Time; onChanged: () => void; cats: ReactNode; landmarks: ReactNode }) {
  const t = useMessages(placeMessages);
  const c = useMessages(contentMessages);
  const gate = useGate();
  const share = useShare();
  const s = useMessages(shared);
  const nameOf = useFullPlaceName();
  const [tab, setTab] = useState<"overview" | "posts">("overview");
  const [rating, setRating] = useState(false);
  const { data, error, reload, setData } = useApi<NeighborhoodDetail>(placeApi(place));

  // A link such as /tehran?place=bazaar&rate=1 opens the rating window once.
  const [asked, setAsked] = useFilter("rate", "");
  const opened = useRef(false);
  const ready = Boolean(data?.score);
  useEffect(() => {
    if (!ready || asked !== "1" || opened.current) return;
    opened.current = true;
    gate(() => setRating(true));
  }, [ready, asked, gate]);
  function closeRating() {
    setRating(false);
    if (asked) setAsked("");
  }

  if (error) return <LoadError error={error} retry={reload} />;
  if (!data?.score) return <Loading />;
  return (
    <Tabs label={t.sections} tabs={{ overview: t.overview, posts: c.tab }} value={tab} onChange={setTab} className="mb-5">
      {tab === "posts" ? (
        <PostList place={place} onNote={reload} />
      ) : (
        <div className="grid gap-6">
          <ScoreTable score={data.score} shown={time} />
          <div className="flex flex-wrap gap-2">
            <Button onClick={() => gate(() => setRating(true))}>{data.my_rating ? t.changeRating : t.rate}</Button>
            <Button variant="plain" onClick={() => void share(placePath(place), nameOf(place))}>
              <ShareIcon className="size-5" />
              {s.share}
            </Button>
          </div>
          <SafetySummary lines={data.safety} />
          {cats}
          {landmarks}
          {rating && (
            <RateDialog
              place={data}
              onClose={closeRating}
              onSaved={(place) => {
                setData(place);
                onChanged();
              }}
            />
          )}
        </div>
      )}
    </Tabs>
  );
}
