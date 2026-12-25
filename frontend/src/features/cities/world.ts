import type { Point } from "@/features/map/geometry";

/** Where the board of each city lies in the real world: its top left corner, and how many board units fit in one degree. */
const frames = {
  tehran: { west: 51.09, north: 35.835, across: 3018.87, down: 3717.4 },
  hamedan: { west: 48.43, north: 34.895, across: 6923.08, down: 8431.72 },
  shiraz: { west: 52.36, north: 29.79, across: 5000, down: 5752.75 },
};

/** Turns a longitude and latitude into a point on the board of a city. */
export const onBoard = (city: keyof typeof frames) => {
  const { west, north, across, down } = frames[city];
  return (longitude: number, latitude: number): Point => [(longitude - west) * across, (north - latitude) * down];
};
export const boardPoint = (city: string, longitude: number, latitude: number): Point | null => (Object.hasOwn(frames, city) ? onBoard(city as keyof typeof frames)(longitude, latitude) : null);

const kilometresPerDegree = 111.2;
/** The distance in kilometres between two points on the board of a city. */
export const kilometresOnBoard = (city: string, [ax, ay]: Point, [bx, by]: Point): number => (Math.hypot(bx - ax, by - ay) / frames[city as keyof typeof frames].down) * kilometresPerDegree;

/** The middle of every city that people can already see on the cities page. */
const middles: Record<string, [longitude: number, latitude: number]> = {
  tehran: [51.389, 35.7],
  hamedan: [48.515, 34.798],
  shiraz: [52.531, 29.61],
  isfahan: [51.668, 32.654],
  tabriz: [46.292, 38.08],
  yazd: [54.357, 31.897],
};
const cityReach = 35;

/** The distance in kilometres, in a straight line over the ground. */
export function kilometresBetween([lonA, latA]: readonly [number, number], [lonB, latB]: readonly [number, number]): number {
  const rad = Math.PI / 180;
  const half = Math.sin(((latB - latA) * rad) / 2) ** 2 + Math.cos(latA * rad) * Math.cos(latB * rad) * Math.sin(((lonB - lonA) * rad) / 2) ** 2;
  return 12742 * Math.asin(Math.sqrt(half));
}

/** The city that a position belongs to, or null far away from all of them. */
export function cityNear(longitude: number, latitude: number): string | null {
  const [nearest] = Object.entries(middles)
    .map(([slug, middle]) => ({ slug, far: kilometresBetween([longitude, latitude], middle) }))
    .sort((a, b) => a.far - b.far);
  return nearest!.far < cityReach ? nearest!.slug : null;
}
