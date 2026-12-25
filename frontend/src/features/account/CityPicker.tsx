"use client";

import { CheckIcon, HeartIcon, HomeIcon, MapIcon } from "@heroicons/react/24/outline";
import { useRouter } from "next/navigation";
import { useState, type ComponentType } from "react";
import { useToast } from "@/components/Toast";
import { Loading, LoadError } from "@/components/Status";
import { useErrorText } from "@/components/useErrorText";
import { hasMap, rememberCity } from "@/features/cities/cities";
import { CityShape } from "@/features/cities/CityShape";
import { useCityName } from "@/features/cities/useCityName";
import { api } from "@/lib/api";
import { useMessages } from "@/lib/i18n/client";
import type { City, Me, Relationship } from "@/lib/types";
import { useApi } from "@/lib/useApi";
import { accountMessages } from "./messages";

const icons: Record<Relationship, ComponentType<{ className?: string }>> = { resident: HomeIcon, frequent_visitor: HeartIcon, tourist: MapIcon };
const choices = Object.keys(icons) as Relationship[];

/** Asks how somebody knows each open city. One press saves, and pressing again takes it back. */
export function CityPicker({ me }: { me: Me }) {
  const t = useMessages(accountMessages);
  const cityName = useCityName();
  const router = useRouter();
  const toast = useToast();
  const errorText = useErrorText();
  const { data: cities, error, reload } = useApi<City[]>("/cities");
  const [chosen, setChosen] = useState<Record<number, Relationship | undefined>>(Object.fromEntries(me.cities.map((one) => [one.city_id, one.relationship])));

  async function choose(city: City, next: Relationship | undefined) {
    const before = chosen[city.id];
    const show = (value: Relationship | undefined) => setChosen((now) => ({ ...now, [city.id]: value }));
    show(next);
    try {
      if (next) await api.put(`/me/cities/${city.id}`, { relationship: next });
      else await api.delete(`/me/cities/${city.id}`);
      if (next === "resident") rememberCity(city.slug);
      toast(next ? t.cityKept(cityName(city), t.relationship[next]) : t.cityForgotten(cityName(city)));
      router.refresh();
    } catch (problem) {
      show(before);
      toast(errorText(problem));
    }
  }

  if (error) return <LoadError error={error} retry={reload} />;
  if (!cities) return <Loading />;
  return (
    <ul className="grid gap-4 sm:grid-cols-[repeat(auto-fill,minmax(16rem,1fr))]">
      {cities
        .filter((city) => city.status === "open")
        .map((city) => (
          <li key={city.id} className={`overflow-hidden rounded-xl border bg-paper ${chosen[city.id] ? "border-teal" : "border-line"}`}>
            {hasMap(city.slug) && <CityShape city={city.slug} className="h-28 p-2" />}
            <div role="group" aria-label={cityName(city)} className="grid gap-1.5 p-3">
              <h3 className="px-1 text-lg">{cityName(city)}</h3>
              {choices.map((key) => {
                const Icon = icons[key];
                const on = chosen[city.id] === key;
                return (
                  <button
                    key={key}
                    type="button"
                    aria-pressed={on}
                    onClick={() => void choose(city, on ? undefined : key)}
                    className="flex min-h-11 items-center gap-2.5 rounded-lg border border-line px-3 text-start font-semibold hover:bg-wash aria-pressed:border-teal aria-pressed:bg-teal aria-pressed:text-white"
                  >
                    <Icon className="size-5 shrink-0" />
                    {t.relationship[key]}
                    {on && <CheckIcon className="ms-auto size-5" />}
                  </button>
                );
              })}
            </div>
          </li>
        ))}
    </ul>
  );
}
