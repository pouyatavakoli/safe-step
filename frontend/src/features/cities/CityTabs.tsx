"use client";

import { Choice } from "@/components/Choice";
import { useMessages } from "@/lib/i18n/client";
import type { City } from "@/lib/types";
import { useApi } from "@/lib/useApi";
import { cityMessages } from "./messages";
import { useCityName } from "./useCityName";

/** Switches between the open cities. With only one it stays away. */
export function CityTabs({ value, onChange }: { value: string; onChange: (city: string) => void }) {
  const t = useMessages(cityMessages);
  const nameOf = useCityName();
  const { data } = useApi<City[]>("/cities");
  const open = data?.filter((city) => city.status === "open") ?? [];
  if (open.length < 2) return null;
  return (
    <div className="mt-5 max-w-xl">
      <Choice legend={t.city} options={open.map((city) => ({ value: city.slug, label: nameOf(city) }))} value={value} onChange={onChange} />
    </div>
  );
}
