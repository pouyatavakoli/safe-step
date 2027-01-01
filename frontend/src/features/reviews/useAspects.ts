"use client";

import { useCallback } from "react";
import { useMessages } from "@/lib/i18n/client";
import type { Aspect } from "@/lib/types";
import { useApi } from "@/lib/useApi";
import { reviewMessages } from "./messages";

/** Names an aspect in the chosen language. */
export function useAspectName() {
  const { names } = useMessages(reviewMessages);
  return useCallback(({ label }: { label: string }) => names[label] ?? label, [names]);
}

/** What people can rate now, in order. */
export function useAspects() {
  const { data: aspects, error, reload } = useApi<Aspect[]>("/aspects");
  return { aspects, error, reload };
}
