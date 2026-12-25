import type { CityMap, Feature, Land, Place } from "./city";
import type { PieceName } from "./drawings";
import { emblemNames, type EmblemName } from "./emblems";
import { area, bounds, contains, edgeDistance, liftAt, outline, project, type Point, type Ring } from "./geometry";

const mix: Record<Land, PieceName[]> = {
  forest: ["tree", "cypress", "tree", "tree", "pomegranate", "cypress"],
  meadow: ["tree", "house", "tree", "flats", "pomegranate", "house"],
  wheat: ["flats", "house", "tree", "flats", "house", "shop"],
  brick: ["house", "courtyard", "house", "dome", "courtyard", "tree"],
  stone: ["hill", "cypress", "hill", "house", "goat", "tree"],
  sand: ["house", "flats", "cypress", "house", "highrise", "tree"],
};

/** What a tile is known for. These drawings come first, so every tile shows them. */
const signs: Record<Feature, PieceName[]> = {
  park: ["pool", "tree", "tree"],
  farm: ["field", "field", "field"],
  factory: ["factory", "factory"],
  train: ["train"],
  market: ["shop", "shop", "shop"],
  campus: ["highrise", "flats"],
  sport: ["pitch"],
  water: ["pool", "cypress"],
  ruins: ["ruin"],
};

/** Numbers that look random but are the same on every visit, so the city never rearranges itself. */
function steadyRandom(text: string) {
  let seed = 7;
  for (const char of text) seed = (seed * 31 + char.charCodeAt(0)) % 2147483646;
  seed += 1;
  return () => (seed = (seed * 48271) % 2147483647) / 2147483647;
}

export type PlacedPiece = { name: PieceName; x: number; y: number; scale: number };

/** Large tiles hold more drawings than small ones. */
const piecesFor = (place: Place) => Math.round(Math.max(4, Math.min(20, Math.abs(area(place.rings[0]!)) / 210)));

/** The way from the middle of a tile to a point on its edge, if it stays on the tile. */
const reaches = (ring: Ring, from: Point, to: Point) => [0.25, 0.5, 0.75, 0.93].every((part) => contains(ring, [from[0] + (to[0] - from[0]) * part, from[1] + (to[1] - from[1]) * part]));

/** Two or three streets that leave the middle of the tile in different directions. */
export function streets(place: Place): { ends: Point[]; path: string } {
  const ring = place.rings[0]!;
  const { centre } = place;
  const sides = ring
    .map((a, i): { middle: Point; length: number } => {
      const b = ring[(i + 1) % ring.length]!;
      return { middle: [(a[0] + b[0]) / 2, (a[1] + b[1]) / 2], length: Math.hypot(a[0] - b[0], a[1] - b[1]) };
    })
    .sort((a, b) => b.length - a.length);
  const angle = ([x, y]: Point) => Math.atan2(y - centre[1], x - centre[0]);
  const ends: Point[] = [];
  for (const { middle } of sides) {
    if (ends.length === 3) break;
    const apart = ends.every((end) => Math.cos(angle(end) - angle(middle)) < 0.35);
    if (apart && reaches(ring, centre, middle)) ends.push(middle);
  }
  const lift = liftAt(centre, true);
  const [x, y] = project(centre, lift);
  const n = (value: number) => value.toFixed(1);
  const path = ends
    .map((end) => {
      const [ex, ey] = project(end, lift);
      return `M${n(x)} ${n(y)}Q${n((x + ex) / 2 + (ey - y) * 0.09)} ${n((y + ey) / 2 - (ex - x) * 0.09)} ${n(ex)} ${n(ey)}`;
    })
    .join("");
  return { ends, path };
}

/** Places drawings on a tile, clear of its edge, its token, its name, its streets and landmarks, and each other. */
export function scatter(place: Place, landmarks: readonly Point[] = []): PlacedPiece[] {
  const ring = place.rings[0]!;
  const random = steadyRandom(place.slug);
  const box = bounds(ring);
  const most = piecesFor(place);
  const { ends } = streets(place);
  const onStreet = (spot: Point) => ends.some((end) => edgeDistance([place.centre, end], spot) < 3.4);
  const spots: Point[] = [];
  const free = (spot: Point, edge: number, gap: number, token: number) => {
    const [dx, dy] = [spot[0] - place.centre[0], spot[1] - place.centre[1]];
    return (
      contains(ring, spot) &&
      edgeDistance(ring, spot) >= edge &&
      !(Math.abs(dx) < 15 * token && dy > -15 * token && dy < 24 * token) &&
      !landmarks.some((at) => Math.abs(at[0] - spot[0]) < 19 && spot[1] - at[1] > -24 && spot[1] - at[1] < 9) &&
      !spots.some((other) => Math.hypot(other[0] - spot[0], (other[1] - spot[1]) * 1.25) < gap)
    );
  };
  // Small tiles have little room, so the rules get softer until at least two drawings fit.
  for (const [edge, gap, token, street] of [[4.5, 10, 1, true], [3, 7, 1, true], [1.6, 5, 0.7, false], [0.6, 3, 0.4, false]] as const) {
    for (let i = 0; i < 320 && spots.length < most; i++) {
      const spot: Point = [box.left + random() * (box.right - box.left), box.top + random() * (box.bottom - box.top)];
      if (free(spot, edge, gap, token) && !(street && onStreet(spot))) spots.push(spot);
    }
    if (spots.length >= Math.min(2, most)) break;
  }
  const first = place.has.flatMap((feature) => signs[feature]);
  const names = spots.map((_, i) => first[i] ?? mix[place.land][Math.floor(random() * 6)]!);
  const lift = liftAt(place.centre, true);
  return spots
    .map((spot, i) => {
      const [x, y] = project(spot, lift);
      return { name: names[i]!, x, y, scale: 0.6 + random() * 0.14 };
    })
    .sort((a, b) => a.y - b.y);
}

/** Moves a landmark aside when it would stand behind the score of its tile. */
export function standClear(at: Point, place: Place | undefined): Point {
  if (!place) return at;
  const [dx, dy] = [at[0] - place.centre[0], at[1] - place.centre[1]];
  if (Math.abs(dx) > 24 || dy < -20 || dy > 44) return at;
  const inside = [Math.sign(dx) || 1, -(Math.sign(dx) || 1)]
    .map((side): Point => [place.centre[0] + side * 26, place.centre[1] + Math.max(-4, Math.min(12, dy))])
    .find((spot) => contains(place.rings[0]!, spot));
  return inside ?? at;
}

const beside: Point[] = [[21, 10], [-21, 10], [0, 31], [23, -9], [-23, -9], [36, 6], [-36, 6]];

/** Where cats live on a tile, and how large they are: beside the score, never on it, and clear of landmarks and each other. */
export function catSpots(place: Place, landmarks: readonly Point[], count: number): { at: Point; scale: number }[] {
  const ring = place.rings[0]!;
  const spots: { at: Point; scale: number }[] = [];
  // On a small tile the cats are smaller, and on the smallest they may sit across its edge.
  for (const [reach, edge, gap, scale] of [[1, 5, 17, 0.5], [0.88, 2, 14, 0.42], [0.8, -Infinity, 12, 0.34], [0.8, -Infinity, 0.1, 0.34]] as const) {
    for (const [dx, dy] of beside) {
      if (spots.length === count) return spots;
      const at: Point = [place.centre[0] + dx * reach, place.centre[1] + dy * reach];
      if (edge > 0 && (!contains(ring, at) || edgeDistance(ring, at) < edge)) continue;
      if ([...landmarks, ...spots.map((spot) => spot.at)].some((other) => Math.hypot(other[0] - at[0], other[1] - at[1]) < gap)) continue;
      spots.push({ at, scale });
    }
  }
  return spots;
}

/** The carving on the back of a locked tile: always the same one for the same place. */
export function carving(place: Place): { name: EmblemName; x: number; y: number; scale: number } {
  const [x, y] = project(place.centre, liftAt(place.centre, false));
  const room = edgeDistance(place.rings[0]!, place.centre);
  return { name: emblemNames[Math.floor(steadyRandom(place.slug)() * emblemNames.length)]!, x, y, scale: Math.min(2.1, (room * 0.8) / 12) };
}

/** How far the side of a tile reaches below it, with a little room. */
const tileSide = 17;
/** The most that a peak rises above its foot, for a ridge of height 1. */
const tallest = 96 * 1.25 + 32;

export type Peak = { front: string; shade: string; snow: string | null; near: boolean };

/** The mountains, which follow the northern or the southern edge of the city. */
export function mountains({ places, ridge }: Pick<CityMap, "places" | "ridge">): { peaks: Peak[]; /** The rock below them. */ ground: { top: string; side: string } | null } {
  const random = steadyRandom(ridge.name);
  const edge = places.flatMap((place) => place.rings.flatMap((ring) => ring.map((point) => project(point, liftAt(place.centre, false)))));
  const north = ridge.side === "north";
  const last = (x: number, reach: number) => (north ? Math.min : Math.max)(...edge.filter((point) => Math.abs(point[0] - x) < reach).map((point) => point[1]));
  // A calm line along the city. In the south, every tile near x is part of every number in this average, so the line never crosses one.
  const calm = (x: number) => {
    const around = Array.from({ length: 13 }, (_, i) => last(x + (i - 6) * 16, 100)).filter(Number.isFinite);
    return around.reduce((sum, y) => sum + y, 0) / around.length;
  };
  /** Where the mountains touch their rock. In the south it is low enough that the highest peak stays below the city. */
  const foot = (x: number) => calm(x) + (north ? 20 : tileSide + tallest * ridge.height);
  const row = (step: number, height: number, down: number, near: boolean) => {
    const peaks: Peak[] = [];
    for (let x = ridge.from; x < ridge.to; x += step) {
      const ys = edge.filter((point) => Math.abs(point[0] - x) < 34).map((point) => point[1]);
      if (!ridge.rock && !ys.length) continue;
      const size = Math.min(1, (x - ridge.from + 80) / 330, (ridge.to + 110 - x) / 260);
      const w = step * (0.95 + random() * 0.35);
      const h = ridge.height * height * size * (0.7 + random() * 0.55);
      const base = ridge.rock ? foot(x) - 40 + down : Math.min(...ys) + down;
      const n = (value: number) => value.toFixed(1);
      const bottom = (at: number) => `${n(at)} ${n(ridge.rock ? foot(at) + down : base + 40)}`;
      peaks.push({
        near,
        front: `M${bottom(x - w)}L${n(x)} ${n(base - h)}L${bottom(x + w)}Z`,
        shade: `M${n(x)} ${n(base - h)}L${bottom(x + w)}L${bottom(x + w * 0.2)}L${n(x - w * 0.1)} ${n(base - h * 0.42)}Z`,
        snow:
          size > 0.55
            ? `M${n(x)} ${n(base - h)}l${n(-w * 0.24)} ${n((h + 40) * 0.24)}l${n(w * 0.13)} ${n(-h * 0.03)}l${n(w * 0.1)} ${n(h * 0.1)}l${n(w * 0.12)} ${n(-h * 0.1)}l${n(w * 0.13)} ${n(h * 0.03)}Z`
            : null,
      });
    }
    return peaks;
  };
  const peaks = [...row(74, 96, 8, false), ...row(52, 52, ridge.rock ? 22 : 16, true)];
  if (!ridge.rock) return { peaks, ground: null };

  // A long tile of rock, pointed at both ends.
  const [start, end] = [ridge.from - 120, ridge.to + 110];
  const upper: Point[] = [];
  const lower: Point[] = [];
  for (let i = 0; i <= 16; i++) {
    const x = start + ((end - start) * i) / 16;
    const half = 34 * Math.sin((Math.PI * i) / 16) ** 0.6;
    upper.push([x, foot(x) + 6 - half * (0.8 + random() * 0.4)]);
    lower.unshift([x, foot(x) + 14 + half * (0.7 + random() * 0.6)]);
  }
  const ring = [...upper, ...lower.slice(1, -1)];
  return { peaks, ground: { top: outline([ring]), side: outline([[...upper, ...lower.map(([x, y]): Point => [x, y + 13])]]) } };
}

/** Finds a parking spot beside a token where the taxi covers no score. */
export function parkTaxi([x, y]: Point, tokens: readonly Point[]): Point {
  const beside: Point[] = [[-30, 8], [30, 8], [-24, -18], [24, -18], [0, -26], [-40, 12], [40, 12], [0, 38]];
  const free = ([dx, dy]: Point) => tokens.every((token) => Math.hypot(token[0] - x - dx, (token[1] - y - dy) * 1.2) > 25);
  const [dx, dy] = beside.find(free) ?? [-44, 14];
  return [x + dx, y + dy];
}

/** One to five dots under a score. More ratings give more dots. */
export function confidenceDots(ratings: number): number {
  if (ratings === 0) return 0;
  return 1 + [8, 20, 40, 65].filter((step) => ratings >= step).length;
}
