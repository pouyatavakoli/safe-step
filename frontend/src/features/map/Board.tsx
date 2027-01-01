"use client";

import { memo, useEffect, useMemo, useRef, useState, type CSSProperties, type KeyboardEvent, type ReactNode } from "react";
import { CatDrawing } from "@/components/Cat";
import { CatOnTile } from "@/features/cats/CatScene";
import { hasMap } from "@/features/cities/cities";
import { useFormat, useLocale, useMessages } from "@/lib/i18n/client";
import { enoughScore, knownScore } from "@/lib/score";
import type { Cat as MapCat, MapArea } from "@/lib/types";
import type { CityMap, Place } from "./city";
import { Piece, PieceDefinitions } from "./drawings";
import { bounds, contains, edgeDistance, liftAt, project, raisedTile, type Point } from "./geometry";
import { locationMessages } from "@/features/location/messages";
import { mapMessages, type Time } from "./messages";
import { arrange, landmarkScale, placeLandmarks, tokenPoint } from "./placing";
import { catSpots, confidenceDots, mountains, scatter, streets } from "./scenery";
import type { Size } from "./camera";
import { useCamera } from "./useCamera";
import type { CameraButtons } from "./ZoomButtons";

const cornersOf = (list: readonly Place[], open: boolean) =>
  bounds(list.flatMap((place) => place.rings[0]!.map((point) => project(point, liftAt(place.centre, open)))));
/** The same box, large enough for some more points. */
const withPoints = (box: ReturnType<typeof bounds>, more: readonly Point[]) => (more.length ? bounds([[box.left, box.top], [box.right, box.bottom], ...more]) : box);
/** A single place far from the others would make the rest very small on a phone. */
function withoutFarOnes(places: readonly Place[]): readonly Place[] {
  const middle = (values: number[]) => values.sort((a, b) => a - b)[Math.floor(values.length / 2)]!;
  const [x, y] = [middle(places.map(({ centre }) => centre[0])), middle(places.map(({ centre }) => centre[1]))];
  const away = ({ centre }: Place) => Math.abs(centre[0] - x);
  const usual = middle(places.map((place) => Math.hypot(place.centre[0] - x, place.centre[1] - y)));
  const near = places.filter((place) => away(place) < usual * 3.2);
  return near.length > 2 ? near : places;
}
const placeZoom = 2.5;
/** Below this zoom a house is smaller than a few pixels. A small city shows its houses earlier, because a phone has fewer of them to draw. */
const detailZoomOf = (city: CityMap) => (city.places.length > 200 ? 0.62 : 0.4);

const layouts = new WeakMap<CityMap, ReturnType<typeof layOut>>();
const layOut = (city: CityMap) => ({
  northToSouth: [...city.places].sort((a, b) => a.centre[1] - b.centre[1]),
  mountains: mountains(city),
  /** Everything a visitor can move to. */
  all: bounds([...city.places.flatMap((place) => place.rings[0]!.map((point) => project(point, liftAt(place.centre, true)))), ...city.horizon.flatMap(({ at: [x, y] }) => [project([x - 90, y - 70]), project([x + 90, y + 50])])]),
  closed: cornersOf(city.places, false),
  /** The nearest famous place outside the city, with its name. */
  far: [...city.horizon].sort((a, b) => a.kilometres - b.kilometres).slice(0, 1).map(({ at }) => project(at)).flatMap(([x, y]): Point[] => [[x - 60, y - 66], [x + 60, y + 50]]),
  boxes: new Map(city.places.map((place) => [place.slug, cornersOf([place], true)])),
  rooms: new Map(city.places.map((place) => [place.slug, edgeDistance(place.rings[0]!, place.centre)])),
});
/** What stays the same for a city, worked out once. */
function layoutOf(city: CityMap) {
  if (!layouts.has(city)) layouts.set(city, layOut(city));
  return layouts.get(city)!;
}

/** From this zoom on, cats move and people can tap them. Below it they are too small for a finger. */
const catZoom = 1.3;
const noSpots: readonly Point[] = [];
const onActivate = (run: () => void) => (event: KeyboardEvent) => {
  if (event.key !== "Enter" && event.key !== " ") return;
  event.preventDefault();
  run();
};

type TileProps = { place: Place; /** Where landmarks stand, so that nothing else is drawn there. */ taken: readonly Point[]; open: boolean; selected: boolean; shaking: boolean; /** Small drawings are left out when nobody could see them. */ detailed: boolean; label?: string; choose?: (slug: string) => void };

const Tile = memo(function Tile({ place, taken, open, selected, shaking, detailed, label, choose }: TileProps) {
  const { top, side } = useMemo(() => raisedTile(place.rings, place.centre, open), [place, open]);
  const pieces = useMemo(() => (open && detailed ? scatter(place, taken) : []), [place, taken, open, detailed]);
  const roads = useMemo(() => (open && detailed ? streets(place).path : ""), [place, open, detailed]);
  return (
    <g
      className={`tile ${choose ? "can-choose" : ""} ${open ? "is-open" : ""} ${selected ? "is-selected" : ""} ${shaking ? "is-shaking" : ""}`}
      data-slug={place.slug}
      onClick={choose && (() => choose(place.slug))}
      {...(label && choose && { role: "button", tabIndex: 0, "aria-label": label, "aria-pressed": selected, onKeyDown: onActivate(() => choose(place.slug)) })}
    >
      <g className="lift">
        <path d={side} fill={open ? `var(--${place.land}-side)` : "var(--locked-side)"} />
        <path className="face" d={top} fill={open ? `var(--${place.land})` : "var(--locked)"} />
        {roads && <path className="road" d={roads} />}
        {pieces.map((piece, i) => (
          <Piece key={i} {...piece} />
        ))}
      </g>
    </g>
  );
});

function Cat({ at: [x, y], says }: { at: Point; says: CityMap["mascot"]["says"] }) {
  const language = useLocale() === "fa" ? "fa" : "en";
  const t = useMessages(mapMessages);
  const [awake, setAwake] = useState(false);
  useEffect(() => {
    if (!awake) return;
    const timer = setTimeout(() => setAwake(false), 1800);
    return () => clearTimeout(timer);
  }, [awake]);
  const wake = () => setAwake(true);
  return (
    <g className="cat" role="button" tabIndex={0} aria-label={t.cat} transform={`translate(${x} ${y}) scale(.8)`} onClick={wake} onKeyDown={onActivate(wake)}>
      <rect x="-16" y="-18" width="32" height="22" fill="transparent" />
      <CatDrawing awake={awake} />
      <text x="8" y="-11">{awake ? says[language] : "z"}</text>
    </g>
  );
}

/** Half of the widest name tag, and the room above it, in pixels. */
const tagRoom = { side: 130, top: 64 };

/** The name of the place under the pointer, large and clear. It moves away from the edges of the map. */
function PlaceTag({ at: [x, y], gap, size, origin, dir, name, score, note }: { at: Point; /** Between the point and the tag. */ gap: number; size: Size; /** Where the visible map starts in its layer. */ origin: Point; dir: "ltr" | "rtl"; name: string; score: string | null; note: string | null }) {
  const within = (value: number, low: number, high: number) => Math.max(low, Math.min(Math.max(low, high), value));
  const [left, middle] = [within(x, 8, size.width - 8), within(y, 8, size.height - 8)];
  const below = middle - gap < tagRoom.top;
  // In the middle over its place, and further to one side near an edge.
  const share = left < tagRoom.side ? left / (2 * tagRoom.side) : left > size.width - tagRoom.side ? 1 - (size.width - left) / (2 * tagRoom.side) : 0.5;
  return (
    <div className="place-tag" dir={dir} aria-hidden="true" style={{ left: origin[0] + left, top: origin[1] + middle + (below ? gap : -gap), transform: `translate(${-share * 100}%, ${below ? 0 : -100}%)` }}>
      <strong>{name}</strong>
      {note && (
        <span>
          {score && <b>{score}</b>}
          {note}
        </span>
      )}
    </div>
  );
}

const fingerSize = 44;

/**
 * A cat that somebody gave a home. It is a small drawing of its own on top of the map.
 * A moving part inside the large drawing would make the browser draw the whole map again and again.
 */
const LivingCat = memo(function LivingCat({ cat, x, y, scale, awake, onChoose }: { cat: MapCat; /** In pixels. */ x: number; y: number; scale: number; awake: boolean; onChoose?: (cat: MapCat) => void }) {
  const t = useMessages(mapMessages);
  const drawing = (
    <svg viewBox="-28 -39 52 43" aria-hidden="true">
      <CatOnTile breed={cat.breed} activity={cat.activity} />
    </svg>
  );
  const [width, height] = [52 * scale, 43 * scale];
  // A finger needs room, also when the cat itself is drawn small.
  const room = (length: number) => (awake ? Math.max(0, fingerSize - length) / 2 : 0);
  const [padX, padY] = [room(width), room(height)];
  const style = { left: x - 28 * scale - padX, top: y - 39 * scale - padY, width: width + 2 * padX, height: height + 2 * padY, padding: `${padY}px ${padX}px` };
  if (!awake || !onChoose) {
    return (
      <span className="living-cat is-still" style={style}>
        {drawing}
      </span>
    );
  }
  return (
    <button type="button" className="living-cat" aria-label={t.livingCat(cat.name)} style={style} onClick={() => onChoose(cat)}>
      {drawing}
    </button>
  );
});

type Props = {
  city: CityMap;
  areas: readonly MapArea[];
  /** The cats that live on the open tiles. */
  cats?: readonly MapCat[];
  onCat?: (cat: MapCat) => void;
  /** Where the visitor stands, in the city. */
  here?: Point | null;
  label: string;
  time?: Time;
  selected?: string | null;
  /** Called with a tile that the visitor chooses. Without it the board is a picture. */
  onChoose?: (slug: string, open: boolean) => void;
  /** Admins see every tile the same way, without scores or cats. */
  managing?: boolean;
  /** An admin is choosing tiles to open or lock: locked ones too, and the map stays where it is. */
  editing?: boolean;
  /** The part of the board, from the bottom, that something else covers. From 0 to 1. */
  covered?: number;
  /** Buttons that sit on the board and move its camera. */
  controls?: (camera: CameraButtons) => ReactNode;
};

const noCats: readonly MapCat[] = [];

export function Board({ city, areas, cats = noCats, onCat, here = null, label, time = "day", selected = null, onChoose, managing = false, editing = false, covered = 0, controls }: Props) {
  const t = useMessages(mapMessages);
  const l = useMessages(locationMessages);
  const format = useFormat();
  const locale = useLocale();
  const interactive = Boolean(onChoose);
  const layout = layoutOf(city);
  const [hovered, setHovered] = useState<string | null>(null);
  const [shaking, setShaking] = useState<string | null>(null);

  const areaOf = useMemo(() => new Map(areas.map((area) => [area.slug, area])), [areas]);
  const openPlaces = useMemo(() => layout.northToSouth.filter((place) => areaOf.get(place.slug)?.status === "open"), [areaOf, layout]);
  const homeBox = useMemo(() => (managing || !openPlaces.length ? layout.closed : withPoints(cornersOf(openPlaces, true), layout.far)), [managing, openPlaces, layout]);

  const narrowHome = useMemo(() => (managing || !openPlaces.length ? layout.closed : cornersOf(withoutFarOnes(openPlaces), true)), [managing, openPlaces, layout]);

  const chosen = selected && !managing && !editing ? city.find(selected) : undefined;
  const { attach, drawn, size, pad, handlers, wasDragged, zoomBy, goHome, closest, furthest, reveal: bringIntoView } = useCamera({
    interactive,
    home: homeBox,
    narrowHome,
    limits: layout.all,
    margin: managing ? { width: 80, height: 160 } : { width: 80, height: 90 },
    target: chosen ? tokenPoint(chosen) : null,
    targetZoom: placeZoom,
    covered,
  });
  const zoom = drawn?.zoom ?? 1;
  const inView = useMemo(() => {
    if (!drawn || !size) return new Set<string>();
    const [left, top] = [-pad * size.width - drawn.x, -pad * size.height - drawn.y].map((edge) => edge / drawn.zoom) as [number, number];
    const [right, bottom] = [left + (size.width * (1 + 2 * pad)) / drawn.zoom, top + (size.height * (1 + 2 * pad)) / drawn.zoom];
    return new Set(city.places.filter((place) => { const box = layout.boxes.get(place.slug)!; return box.left < right && box.right > left && box.top < bottom && box.bottom > top; }).map((place) => place.slug));
  }, [drawn, size, pad, city, layout]);

  const standing = useMemo(() => placeLandmarks(city, openPlaces), [city, openPlaces]);
  /** What stands on each tile, for the small drawings and the cats. */
  const takenOn = useMemo(() => {
    const spots = new Map<string, Point[]>();
    const add = (slug: string | undefined, spot: Point) => slug && spots.set(slug, [...(spots.get(slug) ?? []), spot]);
    for (const { slug, en } of city.landmarks) add(slug, standing.landmarks.get(en)!.spot);
    if (standing.mascot) add(city.mascot.home, standing.mascot.spot);
    return spots;
  }, [city, standing]);

  const catHomes = useMemo(
    () =>
      openPlaces.flatMap((place) => {
        const here = cats.filter((one) => one.neighborhood_slug === place.slug);
        if (!here.length) return [];
        const spots = catSpots(place, takenOn.get(place.slug) ?? noSpots, here.length);
        return here.map((one, i) => ({ cat: one, centre: tokenPoint(place), at: project(spots[i]!.at, liftAt(place.centre, true)), scale: spots[i]!.scale }));
      }),
    [cats, openPlaces, takenOn],
  );

  const areaRef = useRef({ areaOf, onChoose, editing });
  useEffect(() => {
    areaRef.current = { areaOf, onChoose, editing };
  });
  const [choose] = useState(() => (slug: string) => {
    const { areaOf: known, onChoose: tell, editing } = areaRef.current;
    const open = known.get(slug)?.status === "open";
    if (!open && !managing && !editing) setShaking(slug);
    tell?.(slug, open);
  });

  const nameOf = (place: Place) => place[locale === "fa" ? "fa" : "en"];
  const scoreOf = (slug: string) => enoughScore(areaOf.get(slug)?.score, time);
  const confidenceOf = (slug: string) => knownScore(areaOf.get(slug)?.score)?.confidence ?? 0;
  /** The chosen place first, then the ones with the most reviews and votes. */
  const withTokens = managing ? [] : [...openPlaces].sort((a, b) => Number(b.slug === selected) - Number(a.slug === selected) || confidenceOf(b.slug) - confidenceOf(a.slug));
  const arrangement = arrange({
    tokens: withTokens.map((place) => ({ slug: place.slug, at: tokenPoint(place), name: nameOf(place), room: layout.rooms.get(place.slug)!, pin: interactive && place.slug === selected })),
    landmarks: standing.landmarks,
    mascot: interactive && !managing ? standing.mascot : null,
    cats: managing ? [] : catHomes.map(({ cat, centre, at, scale }) => ({ id: cat.id, centre, at, scale })),
    zoom,
    closeUp: catZoom,
  });
  const openNames = new Set(openPlaces.map((place) => place.slug));
  const pointed = interactive && hovered ? city.find(hovered) : undefined;
  const tag = () => {
    if (!pointed || !drawn || !size) return null;
    const open = openNames.has(pointed.slug);
    const score = scoreOf(pointed.slug);
    const [x, y] = open ? tokenPoint(pointed) : project(pointed.centre, liftAt(pointed.centre, false));
    const token = arrangement.tokens.get(pointed.slug);
    // The tile shows its score by itself, unless it only has room for a dot.
    const written = open && score !== null && token !== undefined && !token.dot;
    return (
      <PlaceTag
        at={[drawn.x + x * drawn.zoom, drawn.y + y * drawn.zoom]}
        gap={token ? (token.dot ? 6 : 15) * token.scale * drawn.zoom + 10 : 10}
        size={{ width: size.width, height: size.height * (1 - covered) }}
        origin={[pad * size.width, pad * size.height]}
        dir={locale === "fa" ? "rtl" : "ltr"}
        name={nameOf(pointed)}
        score={open && score !== null ? format.score(score) : null}
        note={!open ? t.notOpen : managing ? t.isOpen : score === null ? t.noScore : written ? null : t.safety[time]}
      />
    );
  };

  const hereOn = useMemo(() => {
    if (!here) return null;
    const under = city.places.find((place) => place.rings.some((ring) => contains(ring, here)));
    return project(here, under ? liftAt(under.centre, openNames.has(under.slug)) : 0);
    // The names are new on every render, but only the open places decide.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [here, city, openPlaces]);

  /** Brings a tile into view when the keyboard reaches one outside it. */
  const reveal = (target: EventTarget) => {
    const element = (target as Element).closest?.<SVGGElement>(".tile");
    const place = element?.matches(":focus-visible") && city.find(element.dataset.slug!);
    if (place) bringIntoView(tokenPoint(place));
  };

  return (
    <div className="board" data-time={time} style={{ "--covered": `${covered * 100}%` } as CSSProperties}>
      <div
        ref={attach}
        className={`layer ${interactive ? "can-move" : ""}`}
        style={{ inset: `${-pad * 100}%`, width: `${(1 + 2 * pad) * 100}%`, height: `${(1 + 2 * pad) * 100}%`, transformOrigin: `${(pad / (1 + 2 * pad)) * 100}% ${(pad / (1 + 2 * pad)) * 100}%` }}
        {...handlers}
        onClickCapture={(event) => wasDragged() && event.detail > 0 && event.stopPropagation()}
      >
      <svg
        role={interactive && !managing ? "group" : "img"}
        aria-label={label}
        onPointerOver={(event) => event.pointerType === "mouse" && setHovered((event.target as Element).closest<SVGGElement>(".tile")?.dataset.slug ?? null)}
        onPointerLeave={() => setHovered(null)}
        onFocus={(event) => {
          reveal(event.target);
          if (event.target.matches(":focus-visible")) setHovered(event.target.closest<SVGGElement>(".tile")?.dataset.slug ?? null);
        }}
        onBlur={() => setHovered(null)}
        onAnimationEnd={() => setShaking(null)}
      >
        <defs>
          <PieceDefinitions time={time} />
        </defs>
        {drawn && size && (
          <g transform={`translate(${drawn.x + pad * size.width} ${drawn.y + pad * size.height}) scale(${drawn.zoom})`}>
            {city.ridge.side === "north" && <Mountains {...layout.mountains} />}
            {city.horizon.map((far) => {
              const [x, y] = project(far.at);
              const name = far[locale === "fa" ? "fa" : "en"];
              return (
                <g key={far.en} className="horizon" role="img" aria-label={t.far(name, format.number(far.kilometres))}>
                  <Piece name={far.kind} x={x} y={y} scale={1.4} />
                  <text x={x} y={y + 32}>
                    {name}
                  </text>
                  <text className="distance" x={x} y={y + 46}>
                    {t.kilometres(format.number(far.kilometres))}
                  </text>
                </g>
              );
            })}
            {layout.northToSouth.map((place) => {
              const open = openNames.has(place.slug);
              const score = scoreOf(place.slug);
              const name = nameOf(place);
              return (
                <Tile
                  key={place.slug}
                  place={place}
                  taken={takenOn.get(place.slug) ?? noSpots}
                  open={open}
                  selected={place.slug === selected}
                  shaking={place.slug === shaking}
                  detailed={zoom >= detailZoomOf(city) && inView.has(place.slug)}
                  label={managing ? undefined : open ? (score === null ? t.unrated(name) : t.tile(name, format.score(score))) : editing ? t.lockedTile(name) : undefined}
                  choose={interactive ? choose : undefined}
                />
              );
            })}
            {city.landmarks.map(({ kind, en }) => {
              const [x, y] = standing.landmarks.get(en)!.at;
              return (
                <g key={en} className={`landmark ${arrangement.hidden.has(en) ? "is-away" : ""}`}>
                  <Piece name={kind} x={x} y={y} scale={landmarkScale} />
                </g>
              );
            })}
            {city.ridge.side === "south" && <Mountains {...layout.mountains} />}
            {arrangement.mascot && <Cat at={standing.mascot!.at} says={city.mascot.says} />}
            <g className="tokens" aria-hidden="true">
              {/* The last one is on top, so the chosen place comes last. */}
              {[...withTokens].reverse().map((place) => {
                const room = arrangement.tokens.get(place.slug);
                if (!room) return null;
                const { scale, dot, name } = room;
                const pinned = interactive && place.slug === selected;
                const [x, y] = tokenPoint(place);
                const scored = !dot && scoreOf(place.slug) !== null;
                const dots = confidenceDots(confidenceOf(place.slug));
                return (
                  <g key={place.slug} transform={`translate(${x} ${y}) scale(${scale})`} className={`${hovered === place.slug ? "is-raised" : ""} ${pinned ? "is-pinned" : ""}`}>
                    <g className="token">
                      {pinned ? (
                        <path className="token-pin" d="M0 21C-3.5 14.5-14 9.5-14 0A14 14 0 0 1 14 0C14 9.5 3.5 14.5 0 21Z" />
                      ) : (
                        <circle cy={scored ? 2.4 : 1.2} r={scored ? 12.6 : 4.6} fill="var(--token-rim)" />
                      )}
                      <circle className="disc" r={pinned && scored ? 11.4 : scored ? 12.6 : 4.6} />
                      {scored && <text y="3.4">{format.score(scoreOf(place.slug))}</text>}
                      {scored && Array.from({ length: dots }, (_, i) => (
                        <circle key={i} cx={(i - (dots - 1) / 2) * 3.7} cy="7.4" r="1.25" fill="var(--color-accent)" />
                      ))}
                    </g>
                    {interactive && name && (
                      <text className="name" y={name.y} style={{ fontSize: name.size }}>
                        {nameOf(place)}
                      </text>
                    )}
                  </g>
                );
              })}
            </g>
          </g>
        )}
      </svg>
      {drawn &&
        size &&
        catHomes
          .filter(({ cat: one }) => inView.has(one.neighborhood_slug) && arrangement.cats.has(one.id))
          .map(({ cat: one, scale }) => {
            const [x, y] = arrangement.cats.get(one.id)!;
            return <LivingCat key={one.id} cat={one} x={drawn.x + pad * size.width + x * drawn.zoom} y={drawn.y + pad * size.height + y * drawn.zoom} scale={scale * drawn.zoom} awake={drawn.zoom >= catZoom} onChoose={onCat} />;
          })}
        {drawn && size && hereOn && <span role="img" aria-label={l.here} className="you-are-here" style={{ left: drawn.x + pad * size.width + hereOn[0] * drawn.zoom, top: drawn.y + pad * size.height + hereOn[1] * drawn.zoom }} />}
        {tag()}
      </div>
      {controls?.({ zoomIn: () => zoomBy(1.5), zoomOut: () => zoomBy(1 / 1.5), home: goHome, closest, furthest })}
      {!hasMap(city.slug) ? null : interactive ? (
        <a href="https://www.openstreetmap.org/copyright" className="credit">
          © OpenStreetMap contributors
        </a>
      ) : (
        <span className="credit">© OpenStreetMap contributors</span>
      )}
    </div>
  );
}

const Mountains = memo(function Mountains({ peaks, ground }: ReturnType<typeof mountains>) {
  return (
    <g className="mountains">
      {ground && <path d={ground.side} fill="var(--stone-side)" />}
      {ground && <path d={ground.top} fill="var(--stone)" />}
      {peaks.map(({ front, shade, snow, near }) => (
        <g key={front}>
          <path d={front} fill={near ? "var(--peak-near)" : "var(--peak-far)"} />
          <path d={shade} fill={near ? "var(--peak-near-shade)" : "var(--peak-far-shade)"} />
          {snow && <path d={snow} fill="var(--snow)" />}
        </g>
      ))}
    </g>
  );
});
