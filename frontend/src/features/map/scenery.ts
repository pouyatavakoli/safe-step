import type { Land, Place } from "./city";
import type { PieceName } from "./drawings";
import { bounds, contains, edgeDistance, liftAt, project, type Point } from "./geometry";

const mix: Record<Land, PieceName[]> = {
  forest: ["tree", "cypress", "tree", "hill"],
  meadow: ["tree", "house", "tree", "flats"],
  wheat: ["flats", "house", "tree", "flats"],
  brick: ["house", "dome", "house", "house"],
  stone: ["hill", "cypress", "hill", "house"],
  sand: ["house", "flats", "cypress", "house"],
};

/** Numbers that look random but are the same on every visit, so the city never rearranges itself. */
function steadyRandom(text: string) {
  let seed = 7;
  for (const char of text) seed = (seed * 31 + char.charCodeAt(0)) % 2147483646;
  seed += 1;
  return () => (seed = (seed * 48271) % 2147483647) / 2147483647;
}

export type PlacedPiece = { name: PieceName; x: number; y: number; scale: number };

const maxPieces = 9;

/** Places drawings on a tile, clear of its edge, its token, its name and each other. */
export function scatter(place: Place): PlacedPiece[] {
  const ring = place.rings[0]!;
  const random = steadyRandom(place.slug);
  const box = bounds(ring);
  const spots: Point[] = [];
  for (let i = 0; i < 260 && spots.length < maxPieces; i++) {
    const spot: Point = [box.left + random() * (box.right - box.left), box.top + random() * (box.bottom - box.top)];
    const [dx, dy] = [spot[0] - place.centre[0], spot[1] - place.centre[1]];
    if (!contains(ring, spot) || edgeDistance(ring, spot) < 4.5) continue;
    if (Math.abs(dx) < 17 && dy > -15 && dy < 30) continue;
    if (spots.some((other) => Math.hypot(other[0] - spot[0], (other[1] - spot[1]) * 1.2) < 11)) continue;
    spots.push(spot);
  }
  const lift = liftAt(place.centre, true);
  return spots
    .sort((a, b) => a[1] - b[1])
    .map((spot) => {
      const [x, y] = project(spot, lift);
      return { name: mix[place.land][Math.floor(random() * 4)]!, x, y, scale: 0.62 + random() * 0.12 };
    });
}

export type Peak = { front: string; shade: string; snow: string | null; near: boolean };

/** The Alborz mountains, which follow the northern edge of the city. */
export function mountains(places: readonly Place[]): Peak[] {
  const random = steadyRandom("alborz");
  const edge = places.flatMap((place) => place.rings.flatMap((ring) => ring.map((point) => project(point, liftAt(place.centre, false)))));
  const row = (step: number, height: number, down: number, near: boolean) => {
    const peaks: Peak[] = [];
    for (let x = 330; x < 1290; x += step) {
      const ys = edge.filter((point) => Math.abs(point[0] - x) < 34).map((point) => point[1]);
      if (!ys.length) continue;
      const size = Math.min(1, (x - 250) / 330, (1400 - x) / 260);
      const w = step * (0.95 + random() * 0.35);
      const h = height * size * (0.7 + random() * 0.55);
      const base = Math.min(...ys) + down;
      const n = (value: number) => value.toFixed(1);
      peaks.push({
        near,
        front: `M${n(x - w)} ${n(base + 40)}L${n(x)} ${n(base - h)}L${n(x + w)} ${n(base + 40)}Z`,
        shade: `M${n(x)} ${n(base - h)}L${n(x + w)} ${n(base + 40)}H${n(x + w * 0.2)}L${n(x - w * 0.1)} ${n(base - h * 0.42)}Z`,
        snow:
          size > 0.55
            ? `M${n(x)} ${n(base - h)}l${n(-w * 0.24)} ${n((h + 40) * 0.24)}l${n(w * 0.13)} ${n(-h * 0.03)}l${n(w * 0.1)} ${n(h * 0.1)}l${n(w * 0.12)} ${n(-h * 0.1)}l${n(w * 0.13)} ${n(h * 0.03)}Z`
            : null,
      });
    }
    return peaks;
  };
  return [...row(74, 96, 8, false), ...row(52, 52, 16, true)];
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
