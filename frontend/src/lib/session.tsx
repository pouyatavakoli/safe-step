"use client";

import { createContext, useContext, type ReactNode } from "react";
import type { Me, PermissionKey } from "./types";

const SessionContext = createContext<Me | null>(null);

/** Holds the user the server found. Call `router.refresh()` after a change to read it again. */
export function SessionProvider({ me, children }: { me: Me | null; children: ReactNode }) {
  return <SessionContext value={me}>{children}</SessionContext>;
}

export const useSession = () => useContext(SessionContext);

export const isAdmin = (me: Me | null) => me?.role === "admin" || me?.role === "owner";

/** Decides only what to show. The API checks every request again. */
export const can = (me: Me | null, key: PermissionKey) => me?.permissions.some((p) => p.key === key) ?? false;

export const loginPath = (next: string) => `/login?next=${encodeURIComponent(next)}`;
