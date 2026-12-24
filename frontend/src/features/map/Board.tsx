"use client";

import { memo, useCallback, useEffect, useMemo, useRef, useState, type KeyboardEvent, type PointerEvent, type ReactNode } from "react";
import { CatDrawing } from "@/components/Cat";
import { useFormat, useLocale, useMessages } from "@/lib/i18n/client";
import type { MapArea } from "@/lib/types";
import { centreOn, fit, pan, zoomAt, type Camera, type Size } from "./camera";
import { findPlace, landmarks, landmarksIn, places, type Place } from "./city";
import { Piece, PieceDefinitions, Taxi } from "./drawings";
import { EmblemDefinitions } from "./emblems";
import { bounds, edgeDistance, liftAt, project, raisedTile, type Point } from "./geometry";
import { mapMessages, type Time } from "./messages";
import { carving, confidenceDots, mountains, parkTaxi, scatter, standClear, streets } from "./scenery";
import { layoutTokens } from "./tokens";

const northToSouth = [...places].sort((a, b) => a.centre[1] - b.centre[1]);
const peaks = mountains(places);
const tokenPoint = (place: Place) => project(place.centre, liftAt(place.centre, true));
const cornersOf = (list: readonly Place[], open: boolean) =>
  bounds(list.flatMap((place) => place.rings[0]!.map((point) => project(point, liftAt(place.centre, open)))));
const placeZoom = 2.5;
const catHome = "saadat-abad";
const taxiHome = "vanak";
const onActivate = (run: () => void) => (event: KeyboardEvent) => {
  if (event.key !== "Enter" && event.key !== " ") return;
  event.preventDefault();
  run();
};

type TileProps = { place: Place; open: boolean; selected: boolean; shaking: boolean; label?: string; choose?: (slug: string) => void };

const Tile = memo(function Tile({ place, open, selected, shaking, label, choose }: TileProps) {
  const { top, side } = useMemo(() => raisedTile(place.rings, place.centre, open), [place, open]);
  const pieces = useMemo(() => (open ? scatter(place, landmarksIn(place.slug).map(({ at }) => standClear(at, place))) : []), [place, open]);
  const roads = useMemo(() => (open ? streets(place).path : ""), [place, open]);
  const emblem = open ? null : carving(place);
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
        {open && <path className="road" d={roads} />}
        {pieces.map((piece, i) => (
          <Piece key={i} {...piece} />
        ))}
        {emblem && <use className="emblem" href={`#emblem-${emblem.name}`} transform={`translate(${emblem.x.toFixed(1)} ${emblem.y.toFixed(1)}) scale(${emblem.scale.toFixed(2)})`} />}
      </g>
    </g>
  );
});

function Cat({ at: [x, y] }: { at: Point }) {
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
      <text x="8" y="-11">{awake ? t.meow : "z"}</text>
    </g>
  );
}

type Props = {
  areas: readonly MapArea[];
  label: string;
  time?: Time;
  selected?: string | null;
  /** Called with a tile that the visitor chooses. Without it the board is a picture. */
  onChoose?: (slug: string, open: boolean) => void;
  /** Admins see every tile the same way, without scores, taxi or cat. */
  managing?: boolean;
  /** Buttons that sit on the board and move its camera. */
  controls?: (camera: { zoomIn: () => void; zoomOut: () => void; home: () => void }) => ReactNode;
};

type View = { kind: "home" } | { kind: "place"; zoom: number } | { kind: "free"; camera: Camera };

export function Board({ areas, label, time = "day", selected = null, onChoose, managing = false, controls }: Props) {
  const t = useMessages(mapMessages);
  const format = useFormat();
  const locale = useLocale();
  const interactive = Boolean(onChoose);
  const svg = useRef<SVGSVGElement>(null);
  const [size, setSize] = useState<Size | null>(null);
  const [view, setView] = useState<View>(selected ? { kind: "place", zoom: placeZoom } : { kind: "home" });
  const [shown, setShown] = useState(selected);
  const [hovered, setHovered] = useState<string | null>(null);
  const [shaking, setShaking] = useState<string | null>(null);
  const [moving, setMoving] = useState(false);

  const areaOf = useMemo(() => new Map(areas.map((area) => [area.slug, area])), [areas]);
  const openPlaces = useMemo(() => northToSouth.filter((place) => areaOf.get(place.slug)?.status === "open"), [areaOf]);
  const homeBox = useMemo(() => (managing || !openPlaces.length ? cornersOf(places, false) : cornersOf(openPlaces, true)), [managing, openPlaces]);

  // Fly to a place when it is chosen, and back home when it is closed.
  if (selected !== shown) {
    setShown(selected);
    if (!managing) setView(selected ? { kind: "place", zoom: Math.max(placeZoom, view.kind === "home" ? 0 : view.kind === "place" ? view.zoom : view.camera.zoom) } : { kind: "home" });
  }

  useEffect(() => {
    const observer = new ResizeObserver(([entry]) => entry && setSize({ width: entry.contentRect.width, height: entry.contentRect.height }));
    observer.observe(svg.current!);
    return () => observer.disconnect();
  }, []);

  /** Works out where the camera is. Null until the board has a size. */
  const resolve = useCallback(
    (from: View): Camera | null => {
      if (from.kind === "free") return from.camera;
      if (!size?.width || !size.height) return null;
      const place = from.kind === "place" && selected ? findPlace(selected) : undefined;
      if (place && from.kind === "place") return centreOn(tokenPoint(place), from.zoom, size);
      return fit(homeBox, size, managing ? { width: 80, height: 160 } : { width: 80, height: 90 });
    },
    [size, selected, homeBox, managing],
  );
  const camera = useMemo(() => resolve(view), [resolve, view]);

  const move = useCallback(
    (change: (camera: Camera) => Camera) =>
      setView((from) => {
        const current = resolve(from);
        return current ? { kind: "free", camera: change(current) } : from;
      }),
    [resolve],
  );
  const zoomBy = (factor: number) => size && move((current) => zoomAt(current, factor, [size.width / 2, size.height / 2]));

  // The wheel listener must be able to stop the page from scrolling, which React's own listener cannot.
  useEffect(() => {
    if (!interactive) return;
    const element = svg.current!;
    let still: ReturnType<typeof setTimeout>;
    const wheel = (event: WheelEvent) => {
      event.preventDefault();
      const box = element.getBoundingClientRect();
      setMoving(true);
      clearTimeout(still);
      still = setTimeout(() => setMoving(false), 120);
      move((current) => zoomAt(current, Math.exp(-event.deltaY * 0.0014), [event.clientX - box.left, event.clientY - box.top]));
    };
    element.addEventListener("wheel", wheel, { passive: false });
    return () => {
      clearTimeout(still);
      element.removeEventListener("wheel", wheel);
    };
  }, [interactive, move]);

  /* Dragging with one pointer, pinching with two. */
  const pointers = useRef(new Map<number, Point>());
  const travelled = useRef(0);
  const pointerDown = (event: PointerEvent) => {
    if (pointers.current.size === 0) travelled.current = 0;
    pointers.current.set(event.pointerId, [event.clientX, event.clientY]);
  };
  const pointerMove = (event: PointerEvent) => {
    const before = pointers.current.get(event.pointerId);
    if (!before) return;
    const now: Point = [event.clientX, event.clientY];
    const [dx, dy] = [now[0] - before[0], now[1] - before[1]];
    travelled.current += Math.hypot(dx, dy);
    if (travelled.current < 5) return;
    svg.current?.setPointerCapture?.(event.pointerId);
    setMoving(true);
    const other = [...pointers.current].find(([id]) => id !== event.pointerId)?.[1];
    pointers.current.set(event.pointerId, now);
    const box = svg.current!.getBoundingClientRect();
    move((current) => {
      if (!other) return pan(current, dx, dy);
      const factor = Math.hypot(now[0] - other[0], now[1] - other[1]) / Math.max(1, Math.hypot(before[0] - other[0], before[1] - other[1]));
      const middle: Point = [(now[0] + other[0]) / 2 - box.left, (now[1] + other[1]) / 2 - box.top];
      return pan(zoomAt(current, factor, middle), dx / 2, dy / 2);
    });
  };
  const pointerUp = (event: PointerEvent) => {
    pointers.current.delete(event.pointerId);
    if (pointers.current.size === 0) setMoving(false);
  };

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
    withTokens.map((place) => ({ slug: place.slug, at: tokenPoint(place), name: nameOf(place), room: roomOf(place) })),
    camera?.zoom ?? 1,
  );
  const openNames = new Set(openPlaces.map((place) => place.slug));
  const cat = interactive && !managing && openNames.has(catHome) ? findPlace(catHome)! : null;
  const taxiAt = !interactive || managing || !openPlaces.length ? null : (openPlaces.find((p) => p.slug === selected) ?? openPlaces.find((p) => p.slug === taxiHome) ?? openPlaces[0]!);
  const taxi = taxiAt && parkTaxi(tokenPoint(taxiAt), [...openPlaces.map(tokenPoint), ...landmarksIn(taxiAt.slug).map(({ at }) => project(standClear(at, taxiAt), liftAt(taxiAt.centre, true)))]);

  /** Brings a tile into view when the keyboard reaches one outside it. */
  const reveal = (target: EventTarget) => {
    const element = (target as Element).closest?.<SVGGElement>(".tile");
    const place = element?.matches(":focus-visible") && findPlace(element.dataset.slug!);
    if (!place || !camera || !size) return;
    const [x, y] = tokenPoint(place);
    const [left, top] = [camera.x + x * camera.zoom, camera.y + y * camera.zoom];
    if (left < 40 || top < 40 || left > size.width - 40 || top > size.height - 80) move((current) => centreOn([x, y], current.zoom, size));
  };

  return (
    <div className="board" data-time={time}>
      <svg
        ref={svg}
        role={interactive && !managing ? "group" : "img"}
        aria-label={label}
        className={`${interactive ? "can-move" : ""} ${moving ? "is-moving" : ""}`}
        onPointerDown={interactive ? pointerDown : undefined}
        onPointerMove={interactive ? pointerMove : undefined}
        onPointerUp={pointerUp}
        onPointerCancel={pointerUp}
        onClickCapture={(event) => travelled.current >= 5 && event.detail > 0 && event.stopPropagation()}
        onPointerOver={(event) => setHovered((event.target as Element).closest<SVGGElement>(".tile")?.dataset.slug ?? null)}
        onPointerLeave={() => setHovered(null)}
        onFocus={(event) => reveal(event.target)}
        onAnimationEnd={() => setShaking(null)}
      >
        <defs>
          <PieceDefinitions time={time} />
          <EmblemDefinitions />
        </defs>
        {camera && (
          <g className="camera" style={{ transform: `translate(${camera.x}px, ${camera.y}px) scale(${camera.zoom})` }}>
            <Mountains />
            {northToSouth.map((place) => {
              const open = openNames.has(place.slug);
              const score = scoreOf(place.slug);
              const name = nameOf(place);
              return (
                <Tile
                  key={place.slug}
                  place={place}
                  open={open}
                  selected={place.slug === selected}
                  shaking={place.slug === shaking}
                  label={open && !managing ? (score === null ? t.unrated(name) : t.tile(name, format.score(score))) : undefined}
                  choose={interactive ? choose : undefined}
                />
              );
            })}
            {landmarks.map(({ kind, at, en, slug }) => {
              const under = slug && findPlace(slug);
              const [x, y] = project(standClear(at, under || undefined), under ? liftAt(under.centre, openNames.has(under.slug)) : 0);
              return (
                <g key={en} className="landmark">
                  <Piece name={kind} x={x} y={y} scale={0.8} />
                </g>
              );
            })}
            {cat && <Cat at={project([cat.centre[0] + 33, cat.centre[1] + 16], liftAt(cat.centre, true))} />}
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
      {controls?.({ zoomIn: () => zoomBy(1.5), zoomOut: () => zoomBy(1 / 1.5), home: () => setView({ kind: "home" }) })}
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

const rooms = new Map<string, number>();
function roomOf(place: Place) {
  if (!rooms.has(place.slug)) rooms.set(place.slug, edgeDistance(place.rings[0]!, place.centre));
  return rooms.get(place.slug)!;
}

const Mountains = memo(function Mountains() {
  return (
    <g className="mountains">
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
