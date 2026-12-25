"use client";

import { BuildingOffice2Icon, HeartIcon, ListBulletIcon, MapIcon, UserCircleIcon } from "@heroicons/react/24/outline";
import Link from "next/link";
import { usePathname } from "next/navigation";
import { cityOnMap } from "@/features/cities/cities";
import { useMessages } from "@/lib/i18n/client";
import { useSession } from "@/lib/session";
import { shared } from "./messages";

/** The main pages, within reach of the thumb. Only for phones. */
export function TabBar() {
  const t = useMessages(shared);
  const path = usePathname();
  const me = useSession();
  const tabs = [
    { href: "/", label: t.map, icon: MapIcon, here: path === "/" || cityOnMap(path) !== null },
    { href: "/neighborhoods", label: t.areas, icon: ListBulletIcon, here: path === "/neighborhoods" },
    { href: "/cities", label: t.cities, icon: BuildingOffice2Icon, here: path === "/cities" },
    { href: "/cats", label: t.cats, icon: HeartIcon, here: path.startsWith("/cats") },
    me
      ? { href: "/account", label: t.me, icon: UserCircleIcon, here: path.startsWith("/account") || path === `/users/${me.id}` }
      : { href: "/login", label: t.login, icon: UserCircleIcon, here: path === "/login" },
  ];
  return (
    <nav aria-label={t.mainPages} className="tab-bar sticky bottom-0 z-30 grid auto-cols-fr grid-flow-col border-t border-line bg-paper md:hidden">
      {tabs.map(({ href, label, icon: Icon, here }) => (
        <Link
          key={href}
          href={href}
          aria-current={here ? "page" : undefined}
          className="grid h-14 content-center justify-items-center gap-0.5 text-xs font-semibold text-muted -outline-offset-2 aria-[current]:text-accent"
        >
          <Icon className="size-6" />
          <span className="max-w-full truncate px-1">{label}</span>
        </Link>
      ))}
    </nav>
  );
}
