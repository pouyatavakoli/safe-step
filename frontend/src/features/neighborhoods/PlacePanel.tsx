"use client";

import { LockClosedIcon, XMarkIcon } from "@heroicons/react/24/outline";
import { useState, type ReactNode } from "react";
import { Button } from "@/components/Button";
import { shared } from "@/components/messages";
import { Sheet } from "@/components/Sheet";
import { Loading, LoadError } from "@/components/Status";
import { Tabs } from "@/components/Tabs";
import { useGate } from "@/components/useGate";
import { CatsHere } from "@/features/cats/CatsHere";
import { contentMessages } from "@/features/content/messages";
import { PostList } from "@/features/content/PostList";
import { landmarksIn, type Place } from "@/features/map/city";
import { landmarkPieces } from "@/features/map/landmarks";
import { mapMessages } from "@/features/map/messages";
import { PlaceShape } from "@/features/map/PlaceShape";
import { SafetySummary } from "@/features/safety/SafetySummary";
import { useFormat, useLocale, useMessages } from "@/lib/i18n/client";
import type { Cat, NeighborhoodDetail } from "@/lib/types";
import { useApi } from "@/lib/useApi";
import { placeMessages } from "./messages";
import { RateDialog } from "./RateDialog";
import { ScoreTable } from "./ScoreTable";

type Props = { place: Place; locked: boolean; onClose: () => void; /** Called when scores may have changed. */ onChanged: () => void; /** Every cat on the map. */ cats?: readonly Cat[]; onCat?: (cat: Cat) => void };

export function PlacePanel({ place, locked, onClose, onChanged, cats = [], onCat = () => {} }: Props) {
  return (
    <Frame place={place} onClose={onClose}>
      {locked ? <Locked slug={place.slug} /> : <Open slug={place.slug} onChanged={onChanged} cats={<CatsHere slug={place.slug} cats={cats.filter((cat) => cat.neighborhood_slug === place.slug)} onCat={onCat} />} />}
    </Frame>
  );
}

function Frame({ place, onClose, children }: { place: Place; onClose: () => void; children: ReactNode }) {
  const t = useMessages(mapMessages);
  const s = useMessages(shared);
  const format = useFormat();
  const fa = useLocale() === "fa";
  const name = fa ? place.fa : place.en;
  return (
    <Sheet
      label={name}
      onClose={onClose}
      header={
        <header className="flex items-center gap-3.5 px-5 md:pt-4">
          <PlaceShape slug={place.slug} />
          <div className="min-w-0">
            <h2 className="text-xl">{name}</h2>
            <p className="text-sm text-muted">
              <bdi lang={fa ? "en" : "fa"}>{fa ? place.en : place.fa}</bdi>
              {" · "}
              {t.district(format.number(place.district))}
            </p>
          </div>
          <button type="button" aria-label={s.close} onClick={onClose} className="ms-auto grid size-11 shrink-0 place-items-center self-start rounded-lg hover:bg-wash">
            <XMarkIcon className="size-5" />
          </button>
        </header>
      }
    >
      {children}
    </Sheet>
  );
}

function Locked({ slug }: { slug: string }) {
  const t = useMessages(placeMessages);
  return (
    <div className="grid gap-6">
      <div className="flex gap-3 rounded-lg bg-wash p-4">
        <LockClosedIcon className="mt-0.5 size-5 shrink-0" />
        <div>
          <p className="font-semibold">{t.lockedTitle}</p>
          <p className="text-muted">{t.lockedLead}</p>
        </div>
      </div>
      <Landmarks slug={slug} />
    </div>
  );
}

/** The famous places on a tile, and stories about the oldest ones. */
function Landmarks({ slug }: { slug: string }) {
  const t = useMessages(placeMessages);
  const language = useLocale() === "fa" ? "fa" : "en";
  const list = landmarksIn(slug);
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

function Open({ slug, onChanged, cats }: { slug: string; onChanged: () => void; cats: ReactNode }) {
  const t = useMessages(placeMessages);
  const c = useMessages(contentMessages);
  const gate = useGate();
  const [tab, setTab] = useState<"overview" | "posts">("overview");
  const [rating, setRating] = useState(false);
  const { data, error, reload, setData } = useApi<NeighborhoodDetail>(`/neighborhoods/${slug}`);

  if (error) return <LoadError error={error} retry={reload} />;
  if (!data?.score) return <Loading />;
  return (
    <Tabs label={t.sections} tabs={{ overview: t.overview, posts: c.tab }} value={tab} onChange={setTab} className="mb-5">
      {tab === "posts" ? (
        <PostList slug={slug} onNote={reload} />
      ) : (
        <div className="grid gap-6">
          <ScoreTable score={data.score} />
          <Button className="justify-self-start" onClick={() => gate(() => setRating(true))}>
            {data.my_rating ? t.changeRating : t.rate}
          </Button>
          <SafetySummary lines={data.safety} />
          {cats}
          <Landmarks slug={slug} />
          {rating && (
            <RateDialog
              place={data}
              onClose={() => setRating(false)}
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
