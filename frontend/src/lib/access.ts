import type { Me, PermissionKey } from "./types";

/* These decide only what to show. The API checks every request again. */

export const isAdmin = (me: Me | null) => me?.role === "admin" || me?.role === "owner";

/** Without a city: whether they may do this in at least one city. */
export const can = (me: Me | null, key: PermissionKey, city?: string) =>
  me?.permissions.some((p) => p.key === key && (city === undefined || p.city_slug === null || p.city_slug === city)) ?? false;

export const loginPath = (next: string) => `/login?next=${encodeURIComponent(next)}`;
export const registerPath = (next: string) => `/register?next=${encodeURIComponent(next)}`;
