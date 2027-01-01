"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import { hasMap } from "@/features/cities/cities";
import { useLocale, useMessages } from "@/lib/i18n/client";
import { Credit } from "@/features/info/Credit";
import { shared } from "./messages";

/** The information pages, for the footer and the menu. */
export const infoLinks = [
  { href: "/help", key: "help" },
  { href: "/about", key: "about" },
  { href: "/rules", key: "rules" },
  { href: "/privacy", key: "privacy" },
  { href: "/terms", key: "terms" },
] as const;

/**
 * Links under every page. The map fills the screen, so there the menu holds them. Other addresses can be a city
 * that an admin added or a missing page, so those look for the map itself.
 */
export function SiteFooter() {
  const t = useMessages(shared);
  const locale = useLocale();
  if (hasMap(usePathname().slice(1))) return null;
  return (
    <footer className="mt-auto [.full-map~&]:hidden border-t border-line bg-paper px-6 py-6">
      <nav aria-label={t.moreLinks} className="mx-auto grid max-w-[1072px] grid-cols-[auto_auto_auto] gap-x-4 text-[15px] sm:flex sm:gap-x-6">
        {infoLinks.map(({ href, key }) => (
          <Link key={href} href={href} className="inline-flex min-h-11 items-center text-muted hover:text-ink hover:underline">
            {t[key]}
          </Link>
        ))}
      </nav>
      <Credit locale={locale} className="mx-auto mt-2 max-w-[1072px] text-[15px] text-muted" />
    </footer>
  );
}
