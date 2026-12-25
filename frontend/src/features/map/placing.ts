import type { CityMap, Place } from "./city";
import type { LandmarkName } from "./drawings";
import { contains, edgeDistance, liftAt, project, type Point } from "./geometry";

/* Decides where scores, names, landmarks and cats stand, so that none covers another. */

export type Box = { left: number; top: number; right: number; bottom: number };
type Shape = readonly [left: number, top: number, width: number, height: number];

/** The room that each drawing takes around its foot. */
const landmarkShapes: Partial<Record<LandmarkName, Shape>> = {
  cablecar: [-26, -36, 50, 36], palace: [-16, -16, 32, 17], mound: [-17, -12, 34, 13], lake: [-26, -10, 52, 18], bridge: [-27, -14, 54, 16], milad: [-7, -60, 14, 60],
  stadium: [-24, -20, 48, 29], gate: [-20, -19, 40, 20], theatre: [-16, -18, 32, 21], azadi: [-22, -28, 44, 34], plane: [-24, -12, 50, 19], museum: [-15, -22, 30, 22],
  golestan: [-17, -31, 34, 31], bazaar: [-19, -21, 38, 24], station: [-19, -15, 38, 15], spring: [-19, -15, 36, 19], tower: [-9, -22, 17, 22], babataher: [-22, -30, 44, 36],
  sevenwalls: [-29, -34, 58, 43], alavian: [-12, -20, 24, 21], plaza: [-25, -24, 50, 33], shrine: [-14, -26, 28, 26], avicenna: [-17, -46, 34, 46], stonelion: [-17, -18, 34, 20],
  inscription: [-24, -26, 49, 30], village: [-20, -19, 41, 20], eram: [-23, -19, 47, 25], qurangate: [-26, -25, 52, 26], hafez: [-21, -25, 42, 30], saadi: [-21, -28, 42, 29],
  arg: [-25, -20, 50, 24], mirrorshrine: [-15, -31, 30, 31], pinkmosque: [-17, -26, 34, 26], fortress: [-24, -14, 48, 17],
};
const usualShape: Shape = [-22, -26, 44, 30];
export const landmarkScale = 0.8;
const catShape: Shape = [-24, -35, 46, 38];
const mascotScale = 0.8;
const mascotShape: Shape = [-16, -20, 32, 24];

const boxAt = ([left, top, width, height]: Shape, [x, y]: Point, scale: number): Box => ({ left: x + left * scale, top: y + top * scale, right: x + (left + width) * scale, bottom: y + (top + height) * scale });
const sizeOf = (box: Box) => (box.right - box.left) * (box.bottom - box.top);
/** How much of the smaller box the other one covers, from 0 to 1. */
export function overlap(a: Box, b: Box): number {
  const width = Math.min(a.right, b.right) - Math.max(a.left, b.left);
  const height = Math.min(a.bottom, b.bottom) - Math.max(a.top, b.top);
  return width <= 0 || height <= 0 ? 0 : (width * height) / Math.min(sizeOf(a), sizeOf(b));
}
const most = (box: Box, others: readonly Box[]) => others.reduce((worst, other) => Math.max(worst, overlap(box, other)), 0);

/** The score stands here, on the raised tile. */
export const tokenPoint = (place: Place) => project(place.centre, liftAt(place.centre, true));
/** Scores on small tiles are a little smaller. */
const roomFactor = (place: Place) => Math.max(0.68, Math.min(1, edgeDistance(place.rings[0]!, place.centre) / 14));
const tokenBox = ([x, y]: Point, scale: number): Box => ({ left: x - 13 * scale, top: y - 13 * scale, right: x + 13 * scale, bottom: y + 15 * scale });

const around: Point[] = [[0, 0], [14, 0], [-14, 0], [0, -14], [0, 14], [26, 2], [-26, 2], [22, -16], [-22, -16], [22, 16], [-22, 16], [38, 0], [-38, 0], [0, -28], [0, 30], [38, -18], [-38, -18], [38, 20], [-38, 20], [52, 0], [-52, 0]];

export type Standing = { /** On the board. */ at: Point; /** In the city, before it is tilted. */ spot: Point; box: Box };

/**
 * Finds a spot for every landmark near its real position, clear of the scores and of each other. The spots do
 * not depend on the zoom, so that nothing jumps.
 */
export function placeLandmarks(city: CityMap, openPlaces: readonly Place[]) {
  const open = new Set(openPlaces);
  const scores = openPlaces.map((place) => tokenBox(tokenPoint(place), roomFactor(place)));
  const taken: Box[] = [];
  const settle = (spot: Point, under: Place | undefined, shape: Shape, scale: number): Standing => {
    const lift = under ? liftAt(under.centre, open.has(under)) : 0;
    let best: (Standing & { cost: number }) | null = null;
    for (const [dx, dy] of around) {
      const moved: Point = [spot[0] + dx, spot[1] + dy];
      const at = project(moved, lift);
      const box = boxAt(shape, at, scale);
      const outside = under && !contains(under.rings[0]!, moved) ? 0.12 : 0;
      const cost = most(box, scores) * 3 + most(box, taken) * 2 + outside + Math.hypot(dx, dy) / 260;
      if (!best || cost < best.cost) best = { at, spot: moved, box, cost };
    }
    taken.push(best!.box);
    return best!;
  };
  const landmarks = new Map<string, Standing>();
  for (const { en, at, kind, slug } of city.landmarks) landmarks.set(en, settle(at, slug ? city.find(slug) : undefined, landmarkShapes[kind] ?? usualShape, landmarkScale));
  const home = openPlaces.find((place) => place.slug === city.mascot.home);
  return { landmarks, mascot: home ? settle([home.centre[0] + 33, home.centre[1] + 16], home, mascotShape, mascotScale) : null };
}

export type TokenInput = { slug: string; at: Point; name: string; /** Room around the centre, in board units. */ room: number; /** The chosen place stands on a pin. */ pin?: boolean };
export type TokenLayout = { scale: number; /** There is no room for the score, so a dot stands for it. A place without a layout has no room at all. */ dot: boolean; name: { size: number; y: number } | null };
export type CatInput = { id: number; centre: Point; /** Where it wants to be. */ at: Point; scale: number };

type Arrangement = { tokens: Map<string, TokenLayout>; hidden: Set<string>; cats: Map<number, Point>; mascot: boolean };

/**
 * Makes everything fit at one zoom. The first tokens win, so the most important ones should come first.
 * Below `closeUp`, a cat without room waits until the visitor comes closer.
 */
export function arrange({ tokens, landmarks = new Map(), mascot = null, cats = [], zoom, closeUp = Infinity }: { tokens: readonly TokenInput[]; landmarks?: ReadonlyMap<string, Standing>; mascot?: Standing | null; cats?: readonly CatInput[]; zoom: number; closeUp?: number }): Arrangement {
  const size = Math.min(1.5, (1.45 / zoom) ** 0.6);
  const placed: { slug: string; at: Point; scale: number; dot: boolean; pin: boolean; text: string; box: Box }[] = [];
  for (const { slug, at, name, room, pin = false } of tokens) {
    const full = Math.min(size, 1.35) * Math.max(0.68, Math.min(1, room / 14));
    const boxes = placed.map((token) => token.box);
    const boxOf = (scale: number, dot: boolean): Box => (pin ? { ...tokenBox(at, scale * 1.1), bottom: at[1] + 23 * scale } : dot ? boxAt([-5, -5, 10, 11], at, scale) : tokenBox(at, scale));
    const scale = pin ? full : [full, full * 0.8].find((one) => most(boxOf(one, false), boxes) < 0.06);
    // The place itself can still be pressed when not even a dot fits.
    if (!scale && most(boxOf(full * 0.9, true), boxes) > 0.1) continue;
    placed.push({ slug, at, text: name, pin, dot: !scale, scale: scale ?? full * 0.9, box: boxOf(scale ?? full * 0.9, !scale) });
  }
  const scores = placed.map((token) => token.box);
  const shown = [...landmarks].filter(([, { box }]) => most(box, scores) < 0.14);
  const solid = [...scores, ...shown.map(([, { box }]) => box)];

  const homes = new Map<number, Point>();
  const catBoxes: Box[] = [];
  for (const { id, centre, at, scale } of cats) {
    const [dx, dy] = [at[0] - centre[0], at[1] - centre[1]];
    const sides: Point[] = [[1, 1], [-1, 1], [1, -1], [-1, -1]];
    const reaches = [1, 1.2, 1.4, 1.65, 1.9, 2.2];
    const wanted = reaches.flatMap((reach) => sides.map(([sideX, sideY]): Point => [centre[0] + dx * reach * sideX, centre[1] + dy * reach * sideY]));
    // When every corner is taken, any direction will do.
    const away = Math.hypot(dx, dy);
    const anywhere = reaches.flatMap((reach) => Array.from({ length: 16 }, (_, i): Point => [centre[0] + away * reach * Math.cos((i * Math.PI) / 8), centre[1] + away * reach * 0.8 * Math.sin((i * Math.PI) / 8)]));
    const options = [...wanted, ...anywhere];
    const covered = options.map((option) => most(boxAt(catShape, option, scale), [...solid, ...catBoxes]));
    const best = covered.findIndex((share) => share < 0.04);
    if (best < 0 && zoom < closeUp) continue;
    const home = options[best < 0 ? covered.indexOf(Math.min(...covered)) : best]!;
    homes.set(id, home);
    catBoxes.push(boxAt(catShape, home, scale));
  }
  const withMascot = mascot !== null && most(mascot.box, [...solid, ...catBoxes]) < 0.12;

  const taken = [...shown.map(([, { box }]) => box), ...catBoxes, ...(withMascot ? [mascot.box] : [])];
  const layout = new Map<string, TokenLayout>();
  for (const { slug, at: [x, y], text, scale, dot, pin, box: own } of placed) {
    const half = (text.length * 5.1 * size) / 2 + 2;
    const lines = [pin ? 34 : dot ? 14 : 24.5, pin ? -19 : dot ? -8 : -17].map((line) => ({ line, y: y + line * scale + (line > 0 ? (size - scale) * 3 : 0) }));
    const others = [...scores.filter((box) => box !== own), ...taken];
    const free = lines.find((option) => most({ left: x - half, right: x + half, top: option.y - 8 * size, bottom: option.y + 3 * size }, others) < 0.02);
    if (free) taken.push({ left: x - half, right: x + half, top: free.y - 8 * size, bottom: free.y + 3 * size });
    layout.set(slug, { scale, dot, name: free ? { size: (9 * size) / scale, y: (free.y - y) / scale } : null });
  }
  return { tokens: layout, hidden: new Set([...landmarks.keys()].filter((name) => !shown.some(([one]) => one === name))), cats: homes, mascot: withMascot };
}
