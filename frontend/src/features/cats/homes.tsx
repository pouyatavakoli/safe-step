"use client";

import { samePlace } from "@/features/cities/cities";
import { useCityName } from "@/features/cities/useCityName";
import { usePlaceName } from "@/features/map/usePlaceName";
import { useFormat, useLocale, useMessages } from "@/lib/i18n/client";
import type { CatShop, PlaceRef } from "@/lib/types";
import { catMessages } from "./messages";

type Home = CatShop["homes"][number] & { name: string };

/** A place as the value of one option. */
export const homeKey = ({ city_slug, neighborhood_slug }: PlaceRef) => `${city_slug}/${neighborhood_slug}`;

/** The neighbourhoods where cats can live, by city and then by name. */
export function useHomes(shop: CatShop): Home[] {
  const locale = useLocale();
  const nameOf = usePlaceName();
  const cities = [...new Set(shop.homes.map((home) => home.city_slug))];
  return shop.homes
    .map((home) => ({ ...home, name: nameOf(home) }))
    .sort((a, b) => cities.indexOf(a.city_slug) - cities.indexOf(b.city_slug) || a.name.localeCompare(b.name, locale));
}

/** The options of a list of homes. With more than one city, each city is a group. */
export function HomeOptions({ homes, now }: { homes: readonly Home[]; /** Where the cat lives already. */ now?: PlaceRef }) {
  const t = useMessages(catMessages);
  const format = useFormat();
  const cityName = useCityName();
  const cities = [...new Set(homes.map((home) => home.city_slug))];
  const options = (city: string) =>
    homes
      .filter((home) => home.city_slug === city)
      .map((home) => {
        const here = now !== undefined && samePlace(home, now);
        return (
          <option key={homeKey(home)} value={homeKey(home)} disabled={!home.free && !here}>
            {here ? home.name : `${home.name} (${home.free ? t.freeHere(home.free, format.number(home.free)) : t.full})`}
          </option>
        );
      });
  if (cities.length < 2) return cities.flatMap(options);
  return cities.map((city) => (
    <optgroup key={city} label={cityName({ slug: city })}>
      {options(city)}
    </optgroup>
  ));
}
