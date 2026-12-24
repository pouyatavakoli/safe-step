"use client";

import { Bars3Icon } from "@heroicons/react/24/outline";
import Link from "next/link";
import { usePathname, useRouter } from "next/navigation";
import type { ReactNode } from "react";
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
  ];

  async function logOut() {
    try {
      await api.post("/auth/logout");
      router.push("/");
      router.refresh();
    } catch (error) {
      toast(errorText(error));
    }
  }

  return (
    <header className="relative z-30 flex h-16 shrink-0 items-center gap-2 border-b border-line bg-paper px-3 md:gap-5 md:px-5">
      <Logo className="max-md:[&_.logo-text]:hidden" />
      <nav aria-label={t.menu} className="flex gap-1 max-md:hidden">
        {pages.map(({ href, label }) => (
          <Link
            key={href}
            href={href}
            aria-current={path === href ? "page" : undefined}
            className="rounded-lg px-3 py-2 font-semibold text-muted hover:bg-wash aria-[current]:bg-wash aria-[current]:text-ink"
          >
            {label}
          </Link>
        ))}
      </nav>
      {children}
      <div className="ms-auto flex items-center gap-2">
        <LanguageButton className="max-md:hidden" />
        {!me && (
          <>
            <ButtonLink href="/login" variant="plain" className="max-sm:hidden">
              {t.login}
            </ButtonLink>
            <ButtonLink href="/register" className="max-md:hidden">
              {t.register}
            </ButtonLink>
          </>
        )}
        <Bell />
        <Menu label={t.menu} button={me ? <Avatar name={me.display_name} /> : <Bars3Icon className="size-6" />} >
          <div className="grid border-b border-line pb-1.5 mb-1.5 md:hidden">
            {pages.map(({ href, label }) => (
              <Link key={href} href={href} className={menuItem}>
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
            <div className="grid md:hidden">
              <Link href="/login" className={menuItem}>
                {t.login}
              </Link>
              <Link href="/register" className={menuItem}>
                {t.register}
              </Link>
            </div>
          )}
          <div className={`grid ${me ? "mt-1.5 border-t border-line pt-1.5" : "max-md:mt-1.5 max-md:border-t max-md:border-line max-md:pt-1.5"}`}>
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
