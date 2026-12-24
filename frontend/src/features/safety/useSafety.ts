"use client";

import { useMessages } from "@/lib/i18n/client";
import type { SafetyDimension } from "@/lib/types";
import { useApi } from "@/lib/useApi";
import { safetyMessages } from "./messages";

/** The choices for safety notes, with their names in the chosen language. */
export function useSafety() {
  const { names } = useMessages(safetyMessages);
  const { data: dimensions, error, reload } = useApi<SafetyDimension[]>("/safety/dimensions");
  const nameOf = ({ key, label }: { key: string; label: string }) => names[key] ?? label;
  const describe = (optionIds: readonly number[]) =>
    (dimensions ?? []).flatMap((dimension) => dimension.options.filter((option) => optionIds.includes(option.id)).map(nameOf));
  return { dimensions, nameOf, describe, error, reload };
}
