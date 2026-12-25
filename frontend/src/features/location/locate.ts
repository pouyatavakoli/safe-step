import { hasMap, loadCity } from "@/features/cities/cities";
import { boardPoint, cityNear } from "@/features/cities/world";
import { contains, type Point } from "@/features/map/geometry";
import { api, ApiError } from "@/lib/api";
import type { MapArea } from "@/lib/types";

/** What we can tell somebody about where they are. */
export type Found =
  | { kind: "open"; city: string; place: string; at: Point }
  /** We know the city, and maybe the neighbourhood, but it is not open yet. */
  | { kind: "building"; city: string; place: string | null; at: Point | null }
  | { kind: "far" };
export type Failure = "refused" | "missing" | "slow";

/** The position never leaves the device. Only the name of the city is part of a request, as on every visit. */
export async function whereIs(longitude: number, latitude: number): Promise<Found> {
  const city = cityNear(longitude, latitude);
  if (!city) return { kind: "far" };
  const at = boardPoint(city, longitude, latitude);
  if (!at || !hasMap(city)) return { kind: "building", city, place: null, at: null };
  const [map, areas] = await Promise.all([
    loadCity(city),
    api.get<MapArea[]>(`/cities/${city}/map`).catch((error: unknown) => {
      // The API hides a city that is not open.
      if (error instanceof ApiError && error.code === "not_found") return [];
      throw error;
    }),
  ]);
  const place = map.places.find(({ rings }) => rings.some((ring) => contains(ring, at)))?.slug ?? null;
  const open = place !== null && areas.some((area) => area.slug === place && area.status === "open");
  return open ? { kind: "open", city, place, at } : { kind: "building", city, place, at: areas.length ? at : null };
}

/** Asks the browser for the position. It rejects with a Failure. */
export function askPosition(): Promise<GeolocationCoordinates> {
  return new Promise((resolve, reject: (reason: Failure) => void) => {
    if (!navigator.geolocation) return reject("missing");
    navigator.geolocation.getCurrentPosition(
      ({ coords }) => resolve(coords),
      ({ code }) => reject(code === 1 ? "refused" : code === 3 ? "slow" : "missing"),
      { enableHighAccuracy: true, timeout: 15_000, maximumAge: 60_000 },
    );
  });
}

type Here = { city: string; at: Point };
let here: Here | null = null;
const listeners = new Set<() => void>();
/** Keeps the position while people move between pages. It is gone when they close the site. */
export const hereStore = {
  get: () => here,
  set: (next: Here | null) => {
    here = next;
    listeners.forEach((listener) => listener());
  },
  subscribe: (listener: () => void) => {
    listeners.add(listener);
    return () => void listeners.delete(listener);
  },
};
