"use client";

import { ChevronDownIcon, LockClosedIcon } from "@heroicons/react/24/outline";
import Link from "next/link";
import { Menu, menuItem } from "@/components/Menu";
import { useMessages } from "@/lib/i18n/client";
import type { City } from "@/lib/types";
import { useApi } from "@/lib/useApi";
import { cityPath } from "./cities";
import { cityMessages } from "./messages";
import { useCityName } from "./useCityName";

/** The name of the city on its map. It opens a list to change city. */
export function CityMenu({ city, name: stored }: { city: string; /** The name of the city in the API. */ name?: string }) {
  const t = useMessages(cityMessages);
  const nameOf = useCityName();
  const { data } = useApi<City[]>("/cities");
  const name = nameOf({ slug: city, name: stored });
  return (
    <Menu
      align="start"
      label={t.change(name)}
      buttonClass="flex min-h-11 items-center gap-2 rounded-xl border border-line bg-paper px-4 font-display text-2xl leading-none hover:bg-wash"
      button={
        <>
          <span className="pt-1">{name}</span>
          <ChevronDownIcon className="size-4 text-muted" />
        </>
      }
    >
      {data?.map((one) =>
        one.status === "open" ? (
          <Link key={one.slug} href={cityPath(one.slug)} aria-current={one.slug === city ? "page" : undefined} className={`${menuItem} aria-[current]:bg-wash aria-[current]:font-bold`}>
            {nameOf(one)}
          </Link>
        ) : (
          <span key={one.slug} className={`${menuItem} text-muted hover:bg-transparent`}>
            {nameOf(one)}
            <LockClosedIcon className="ms-auto size-4" />
            <span className="sr-only">{t.locked}</span>
          </span>
        ),
      )}
      <Link href="/cities" className={`${menuItem} mt-1.5 border-t border-line text-teal`}>
        {t.all}
      </Link>
      <Link href="/cities#offline" className={`${menuItem} text-teal`}>
        {t.offline}
      </Link>
    </Menu>
  );
}
