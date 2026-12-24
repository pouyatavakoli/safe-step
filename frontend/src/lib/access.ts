import type { Me, PermissionKey } from "./types";

/* These decide only what to show. The API checks every request again. */

export const isAdmin = (me: Me | null) => me?.role === "admin" || me?.role === "owner";

export const can = (me: Me | null, key: PermissionKey) => me?.permissions.some((p) => p.key === key) ?? false;

export const loginPath = (next: string) => `/login?next=${encodeURIComponent(next)}`;
