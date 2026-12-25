"use client";

import { Bars3Icon } from "@heroicons/react/24/outline";
import Link from "next/link";
import { usePathname, useRouter } from "next/navigation";
import type { ReactNode } from "react";
import { cityOnMap } from "@/features/cities/cities";
import { saveRecent } from "@/features/search/recent";
import { InstallItem } from "@/features/pwa/InstallCard";
import { Bell } from "@/features/notifications/Bell";
import { isAdmin } from "@/lib/access";
import { api } from "@/lib/api";
import { useMessages } from "@/lib/i18n/client";
import { useSession } from "@/lib/session";
import { Avatar } from "./Avatar";
import { ButtonLink } from "./Button";
import { LanguageButton } from "./LanguageButton";
import { Logo } from "./Logo";
import { Menu, menuItem } from "./Menu";
import { shared } from "./messages";
import { infoLinks } from "./SiteFooter";
import { useToast } from "./Toast";
import { useErrorText } from "./useErrorText";

export function SiteHeader({ children }: { children?: ReactNode }) {
  const t = useMessages(shared);
  const me = useSession();
  const path = usePathname();
  const router = useRouter();
  const toast = useToast();
  const errorText = useErrorText();
  const pages = [
    { href: "/", label: t.map },
    { href: "/cities", label: t.cities },
    { href: "/neighborhoods", label: t.neighborhoods },
    { href: "/cats", label: t.cats },
  ];

  async function logOut() {
    try {
      await api.post("/auth/logout");
      // What they searched for is theirs too.
      saveRecent([]);
      router.push("/");
      router.refresh();
    } catch (error) {
      toast(errorText(error));
    }
  }

  return (
    <header className="site-header relative z-30 flex shrink-0 items-center gap-2 border-b border-line bg-paper md:gap-4 lg:gap-5">
      <Logo className="max-md:[&_.logo-text]:hidden" />
      <nav aria-label={t.menu} className="flex gap-1 max-md:hidden">
        {pages.map(({ href, label }) => (
          <Link
            key={href}
            href={href}
            aria-current={path === href || (href === "/" && cityOnMap(path)) ? "page" : undefined}
            className="rounded-lg px-3 py-2 font-semibold text-muted hover:bg-wash aria-[current]:bg-wash aria-[current]:text-ink"
          >
            {label}
          </Link>
        ))}
      </nav>
      {children}
      <div className="ms-auto flex items-center gap-2">
        <LanguageButton className="max-lg:hidden" />
        {!me && (
          <>
            <ButtonLink href="/login" variant="plain" className="max-lg:hidden">
              {t.login}
            </ButtonLink>
            <ButtonLink href="/register" className="max-lg:hidden">
              {t.register}
            </ButtonLink>
          </>
        )}
        <Bell />
        <Menu label={t.menu} button={me ? <Avatar name={me.display_name} /> : <Bars3Icon className="size-6" />} >
          <div className="mb-1.5 grid border-b border-line pb-1.5 lg:hidden">
            {pages.map(({ href, label }) => (
              <Link key={href} href={href} className={`${menuItem} md:hidden`}>
                {label}
              </Link>
            ))}
            <LanguageButton className="font-normal" />
          </div>
          {me ? (
            <>
              <p className="truncate px-3 py-1.5 font-bold">{me.display_name}</p>
              <Link href="/account" className={menuItem}>
                {t.account}
              </Link>
              <Link href={`/users/${me.id}`} className={menuItem}>
                {t.profile}
              </Link>
              <Link href="/account/settings" className={menuItem}>
                {t.settings}
              </Link>
              {isAdmin(me) && (
                <Link href="/admin" className={menuItem}>
                  {t.admin}
                </Link>
              )}
              <button type="button" onClick={logOut} className={`${menuItem} mt-1.5 border-t border-line`}>
                {t.logout}
              </button>
            </>
          ) : (
            <div className="grid lg:hidden">
              <Link href="/login" className={menuItem}>
                {t.login}
              </Link>
              <Link href="/register" className={menuItem}>
                {t.register}
              </Link>
            </div>
          )}
          <div className={`grid ${me ? "mt-1.5 border-t border-line pt-1.5" : "max-lg:mt-1.5 max-lg:border-t max-lg:border-line max-lg:pt-1.5"}`}>
            <InstallItem />
            {infoLinks.map(({ href, key }) => (
              <Link key={href} href={href} className={menuItem}>
                {t[key]}
              </Link>
            ))}
          </div>
        </Menu>
      </div>
    </header>
  );
}
