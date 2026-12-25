"use client";

import { memo, useEffect, useMemo, useRef, useState, type CSSProperties, type KeyboardEvent, type ReactNode } from "react";
import { CatDrawing } from "@/components/Cat";
import { CatOnTile } from "@/features/cats/CatScene";
import { useFormat, useLocale, useMessages } from "@/lib/i18n/client";
import type { Cat as MapCat, MapArea } from "@/lib/types";
import type { CityMap, Place } from "./city";
import { Piece, PieceDefinitions, Taxi } from "./drawings";
import { EmblemDefinitions } from "./emblems";
import { bounds, edgeDistance, liftAt, project, raisedTile, type Point } from "./geometry";
import { mapMessages, type Time } from "./messages";
import { carving, catSpots, confidenceDots, mountains, parkTaxi, scatter, standClear, streets } from "./scenery";
import { layoutTokens } from "./tokens";
import { useCamera } from "./useCamera";
import type { CameraButtons } from "./ZoomButtons";

const tokenPoint = (place: Place) => project(place.centre, liftAt(place.centre, true));
const cornersOf = (list: readonly Place[], open: boolean) =>
  bounds(list.flatMap((place) => place.rings[0]!.map((point) => project(point, liftAt(place.centre, open)))));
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
const mascotSpot = (place: Place): Point => [place.centre[0] + 33, place.centre[1] + 16];
const onActivate = (run: () => void) => (event: KeyboardEvent) => {
  if (event.key !== "Enter" && event.key !== " ") return;
  event.preventDefault();
  run();
};

type TileProps = { city: CityMap; place: Place; open: boolean; selected: boolean; shaking: boolean; /** Small drawings are left out when nobody could see them. */ detailed: boolean; label?: string; choose?: (slug: string) => void };

const Tile = memo(function Tile({ city, place, open, selected, shaking, detailed, label, choose }: TileProps) {
  const { top, side } = useMemo(() => raisedTile(place.rings, place.centre, open), [place, open]);
  const pieces = useMemo(() => (open && detailed ? scatter(place, city.landmarksIn(place.slug).map(({ at }) => standClear(at, place))) : []), [city, place, open, detailed]);
  const roads = useMemo(() => (open && detailed ? streets(place).path : ""), [place, open, detailed]);
  const emblem = open || !detailed ? null : carving(place);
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
        {emblem && <use className="emblem" href={`#emblem-${emblem.name}`} transform={`translate(${emblem.x.toFixed(1)} ${emblem.y.toFixed(1)}) scale(${emblem.scale.toFixed(2)})`} />}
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
  label: string;
  time?: Time;
  selected?: string | null;
  /** Called with a tile that the visitor chooses. Without it the board is a picture. */
  onChoose?: (slug: string, open: boolean) => void;
  /** Admins see every tile the same way, without scores, taxi or cat. */
  managing?: boolean;
  /** The part of the board, from the bottom, that something else covers. From 0 to 1. */
  covered?: number;
  /** Buttons that sit on the board and move its camera. */
  controls?: (camera: CameraButtons) => ReactNode;
};

const noCats: readonly MapCat[] = [];

export function Board({ city, areas, cats = noCats, onCat, label, time = "day", selected = null, onChoose, managing = false, covered = 0, controls }: Props) {
  const t = useMessages(mapMessages);
  const format = useFormat();
  const locale = useLocale();
  const interactive = Boolean(onChoose);
  const layout = layoutOf(city);
  const [hovered, setHovered] = useState<string | null>(null);
  const [shaking, setShaking] = useState<string | null>(null);

  const areaOf = useMemo(() => new Map(areas.map((area) => [area.slug, area])), [areas]);
  const openPlaces = useMemo(() => layout.northToSouth.filter((place) => areaOf.get(place.slug)?.status === "open"), [areaOf, layout]);
  const homeBox = useMemo(() => (managing || !openPlaces.length ? layout.closed : cornersOf(openPlaces, true)), [managing, openPlaces, layout]);

  const chosen = selected && !managing ? city.find(selected) : undefined;
  const { attach, drawn, size, pad, handlers, wasDragged, zoomBy, goHome, closest, furthest, reveal: bringIntoView } = useCamera({
    interactive,
    home: homeBox,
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

  const catHomes = useMemo(
    () =>
      openPlaces.flatMap((place) => {
        const here = cats.filter((one) => one.neighborhood_slug === place.slug);
        if (!here.length) return [];
        const taken = city.landmarksIn(place.slug).map(({ at }) => standClear(at, place));
        if (place.slug === city.mascot.home) taken.push(mascotSpot(place));
        const spots = catSpots(place, taken, here.length);
        return here.map((one, i) => ({ cat: one, at: project(spots[i]!.at, liftAt(place.centre, true)), scale: spots[i]!.scale }));
      }),
    [cats, openPlaces, city],
  );

  const areaRef = useRef({ areaOf, onChoose });
  useEffect(() => {
    areaRef.current = { areaOf, onChoose };
  });
  const [choose] = useState(() => (slug: string) => {
    const { areaOf: known, onChoose: tell } = areaRef.current;
    const open = known.get(slug)?.status === "open";
    if (!open && !managing) setShaking(slug);
    tell?.(slug, open);
  });

  const nameOf = (place: Place) => place[locale === "fa" ? "fa" : "en"];
  const scoreOf = (slug: string) => areaOf.get(slug)?.score?.[time] ?? null;
  const withTokens = managing ? [] : [...openPlaces].sort((a, b) => Number(b.slug === selected) - Number(a.slug === selected));
  const tokenLayout = layoutTokens(
    withTokens.map((place) => ({ slug: place.slug, at: tokenPoint(place), name: nameOf(place), room: layout.rooms.get(place.slug)! })),
    zoom,
  );
  const openNames = new Set(openPlaces.map((place) => place.slug));
  const cat = interactive && !managing && openNames.has(city.mascot.home) ? city.find(city.mascot.home)! : null;
  const taxiAt = !interactive || managing || !openPlaces.length ? null : (openPlaces.find((p) => p.slug === selected) ?? openPlaces.find((p) => p.slug === city.taxi) ?? openPlaces[0]!);
  const taxi = taxiAt && parkTaxi(tokenPoint(taxiAt), [...openPlaces.map(tokenPoint), ...city.landmarksIn(taxiAt.slug).map(({ at }) => project(standClear(at, taxiAt), liftAt(taxiAt.centre, true)))]);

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
        onFocus={(event) => reveal(event.target)}
        onAnimationEnd={() => setShaking(null)}
      >
        <defs>
          <PieceDefinitions time={time} />
          <EmblemDefinitions />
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
                  city={city}
                  place={place}
                  open={open}
                  selected={place.slug === selected}
                  shaking={place.slug === shaking}
                  detailed={zoom >= detailZoomOf(city) && inView.has(place.slug)}
                  label={open && !managing ? (score === null ? t.unrated(name) : t.tile(name, format.score(score))) : undefined}
                  choose={interactive ? choose : undefined}
                />
              );
            })}
            {city.landmarks.map(({ kind, at, en, slug }) => {
              const under = slug && city.find(slug);
              const [x, y] = project(standClear(at, under || undefined), under ? liftAt(under.centre, openNames.has(under.slug)) : 0);
              return (
                <g key={en} className="landmark">
                  <Piece name={kind} x={x} y={y} scale={0.8} />
                </g>
              );
            })}
            {city.ridge.side === "south" && <Mountains {...layout.mountains} />}
            {cat && <Cat at={project(mascotSpot(cat), liftAt(cat.centre, true))} says={city.mascot.says} />}
            <g className="tokens" aria-hidden="true">
              {withTokens.map((place) => {
                const { scale, nameSize, nameShown } = tokenLayout.get(place.slug)!;
                const [x, y] = tokenPoint(place);
                const scored = scoreOf(place.slug) !== null;
                const dots = confidenceDots(areaOf.get(place.slug)?.score?.rating_count ?? 0);
                return (
                  <g key={place.slug} transform={`translate(${x} ${y}) scale(${scale})`} className={hovered === place.slug ? "is-raised" : ""}>
                    <g className="token">
                      <circle cy={scored ? 2.4 : 1.2} r={scored ? 12.6 : 4.6} fill="var(--token-rim)" />
                      <circle className="disc" r={scored ? 12.6 : 4.6} />
                      {scored && <text y="3.4">{format.score(scoreOf(place.slug))}</text>}
                      {scored && Array.from({ length: dots }, (_, i) => (
                        <circle key={i} cx={(i - (dots - 1) / 2) * 3.7} cy="7.4" r="1.25" fill="var(--color-accent)" />
                      ))}
                    </g>
                    {interactive && nameShown && (
                      <text className="name" y={scored ? 24 : 14} style={{ fontSize: nameSize }}>
                        {nameOf(place)}
                      </text>
                    )}
                  </g>
                );
              })}
            </g>
            {taxi && (
              <g className="taxi" style={{ transform: `translate(${taxi[0]}px, ${taxi[1]}px) scale(.72)` }}>
                <Taxi />
              </g>
            )}
          </g>
        )}
      </svg>
      {drawn &&
        size &&
        catHomes
          .filter(({ cat: one }) => inView.has(one.neighborhood_slug))
          .map(({ cat: one, at: [x, y], scale }) => (
            <LivingCat key={one.id} cat={one} x={drawn.x + pad * size.width + x * drawn.zoom} y={drawn.y + pad * size.height + y * drawn.zoom} scale={scale * drawn.zoom} awake={drawn.zoom >= catZoom} onChoose={onCat} />
          ))}
      </div>
      {controls?.({ zoomIn: () => zoomBy(1.5), zoomOut: () => zoomBy(1 / 1.5), home: goHome, closest, furthest })}
      {interactive ? (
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
