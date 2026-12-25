"use client";

import { useCityName } from "@/features/cities/useCityName";
import { useMessages } from "@/lib/i18n/client";
import type { City, Permission } from "@/lib/types";
import { useApi } from "@/lib/useApi";
import { adminMessages } from "./messages";

/** Says where a permission works. It reads the cities only when a permission is limited to one. */
export function useScopeName(permissions: readonly Permission[]) {
  const t = useMessages(adminMessages);
  const nameOf = useCityName();
  const { data: cities } = useApi<City[]>(permissions.some((permission) => permission.city_id !== null) ? "/cities" : null);
  return ({ city_id }: Permission) => {
    if (city_id === null) return t.everywhere;
    const city = cities?.find(({ id }) => id === city_id);
    return city ? nameOf(city) : "…";
  };
}
