"use client";

import { Select } from "@/components/Field";
import { cityMessages } from "@/features/cities/messages";
import { useCityName } from "@/features/cities/useCityName";
import { can } from "@/lib/access";
import { useMessages } from "@/lib/i18n/client";
import { useSession } from "@/lib/session";
import type { City, PermissionKey } from "@/lib/types";
import { useApi } from "@/lib/useApi";
import { useFilter } from "@/lib/useFilter";

/** The city an admin works on, out of those where they hold a permission, and a list to change it. */
export function useAdminCity(key: PermissionKey) {
  const t = useMessages(cityMessages);
  const me = useSession();
  const nameOf = useCityName();
  const { data, error, reload } = useApi<City[]>("/cities");
  const [wanted, setWanted] = useFilter("city", "");
  const cities = data?.filter((city) => can(me, key, city.slug));
  const city = cities?.find((one) => one.slug === wanted) ?? cities?.find((one) => one.total_count > 0) ?? cities?.[0];
  const picker =
    city && cities!.length > 1 ? (
      <Select aria-label={t.city} value={city.slug} onChange={(event) => setWanted(event.target.value)} className="w-auto">
        {cities!.map((one) => (
          <option key={one.slug} value={one.slug}>
            {nameOf(one)}
          </option>
        ))}
      </Select>
    ) : null;
  return { city: city ?? null, picker, error, reload };
}
