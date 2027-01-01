"use client";

import { Suspense, useMemo } from "react";
import { useCity } from "@/features/cities/useCity";
import { Piece, PieceDefinitions } from "@/features/map/drawings";
import { liftAt, project, raisedTile } from "@/features/map/geometry";
import { scatter, streets } from "@/features/map/scenery";
import { loneTile } from "@/features/map/tiles";
import { Loading } from "@/components/Status";
import type { CatActivity, CatBreed, PlaceRef } from "@/lib/types";
import { CatArt } from "./CatArt";

type Props = { place: PlaceRef; breed: CatBreed; activity: CatActivity; label: string; tag: string };

/** One neighbourhood, close up, with a cat in it. */
export function CatScene(props: Props) {
  return (
    <Suspense fallback={<div className="aspect-[96/66] w-full rounded-xl bg-wash"><Loading fill /></div>}>
      <Scene {...props} />
    </Suspense>
  );
}

function Scene({ place: { city_slug, neighborhood_slug: slug }, breed, activity, label, tag }: Props) {
  const city = useCity(city_slug);
  const place = useMemo(() => city.find(slug) ?? loneTile(slug), [city, slug]);
  const drawn = useMemo(() => {
    const [x, y] = project(place.centre, liftAt(place.centre, true));
    return {
      at: [x, y] as const,
      tile: raisedTile(place.rings, place.centre, true),
      road: streets(place).path,
      pieces: scatter(place, [place.centre]).filter((piece) => Math.abs(piece.x - x) > 24 || piece.y < y - 26 || piece.y > y + 12),
    };
  }, [place]);
  const [x, y] = drawn.at;
  return (
    <svg viewBox={`${x - 48} ${y - 42} 96 66`} role="img" aria-label={label} className="cat-scene block w-full rounded-xl">
      <defs>
        <PieceDefinitions time="day" />
      </defs>
      <path d={drawn.tile.side} fill={`var(--${place.land}-side)`} />
      <path d={drawn.tile.top} fill={`var(--${place.land})`} stroke="#fff" strokeWidth="1.6" strokeLinejoin="round" />
      <path d={drawn.road} fill="none" stroke="#fff8e580" strokeWidth="2.4" strokeLinecap="round" />
      {drawn.pieces.map((piece, i) => (
        <Piece key={i} {...piece} />
      ))}
      <g transform={`translate(${x} ${y + 5})`}>
        <CatOnTile breed={breed} activity={activity} />
        <text className="cat-tag" y="10" fontSize="6">
          {tag}
        </text>
      </g>
    </svg>
  );
}

/** A cat that also wanders when it walks. */
export function CatOnTile({ breed, activity }: { breed: CatBreed; activity: CatActivity }) {
  return (
    <g className={activity === "walk" ? "cat-stroll" : undefined}>
      <CatArt breed={breed} activity={activity} />
    </g>
  );
}
