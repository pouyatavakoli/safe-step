"use client";

import { createContext, useContext, type ReactNode } from "react";
import type { Me } from "./types";

const SessionContext = createContext<Me | null>(null);

/** Holds the user the server found. Call `router.refresh()` after a change to read it again. */
export function SessionProvider({ me, children }: { me: Me | null; children: ReactNode }) {
  return <SessionContext value={me}>{children}</SessionContext>;
}

export const useSession = () => useContext(SessionContext);
