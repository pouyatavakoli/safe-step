"use client";

import { ArrowUturnLeftIcon, Bars3Icon, AdjustmentsHorizontalIcon, BuildingOffice2Icon, ChatBubbleLeftRightIcon, FlagIcon, HeartIcon, LightBulbIcon, MapIcon, Squares2X2Icon, UserGroupIcon, UsersIcon } from "@heroicons/react/24/outline";
import Link from "next/link";
import { usePathname } from "next/navigation";
import { useState, type ComponentType, type ReactNode } from "react";
import { CloseButton } from "@/components/CloseButton";
import { EmptyState } from "@/components/EmptyState";
import { LanguageButton } from "@/components/LanguageButton";
import { Logo } from "@/components/Logo";
import { shared } from "@/components/messages";
import { careMessages } from "@/features/cats/careMessages";
import { can } from "@/lib/access";
import { useMessages } from "@/lib/i18n/client";
import { useSession } from "@/lib/session";
import type { Me, PermissionKey } from "@/lib/types";
import { adminMessages } from "./messages";
import { moderationMessages } from "./moderationMessages";
import { placeAdminMessages } from "./placeMessages";
import { teamMessages } from "./teamMessages";

type Item = { href: string; label: string; icon: ComponentType<{ className?: string }>; show: (me: Me) => boolean };

/** The admin area. It has its own layout, so it never looks like part of the public site. */
export function AdminShell({ children }: { children: ReactNode }) {
  const t = useMessages(adminMessages);
  const p = useMessages(placeAdminMessages);
  const m = useMessages(moderationMessages);
  const team = useMessages(teamMessages);
  const cats = useMessages(careMessages);
  const s = useMessages(shared);
  const me = useSession();
  const path = usePathname();
  const [open, setOpen] = useState(false);
  const needs = (key: PermissionKey) => (user: Me) => can(user, key);
  const items: Item[] = [
    { href: "/admin", label: t.overview, icon: Squares2X2Icon, show: () => true },
    { href: "/admin/neighborhoods", label: p.neighborhoods, icon: MapIcon, show: needs("neighborhoods.manage") },
    { href: "/admin/cities", label: p.cities, icon: BuildingOffice2Icon, show: needs("cities.manage") },
    { href: "/admin/reports", label: m.reports, icon: FlagIcon, show: needs("reports.review") },
    { href: "/admin/posts", label: m.allPosts, icon: ChatBubbleLeftRightIcon, show: needs("content.moderate") },
    { href: "/admin/users", label: m.users, icon: UsersIcon, show: needs("users.view") },
    { href: "/admin/team", label: team.team, icon: UserGroupIcon, show: needs("admins.manage") },
    { href: "/admin/safety", label: team.safety, icon: LightBulbIcon, show: needs("safety.manage") },
    { href: "/admin/cats", label: cats.admin, icon: HeartIcon, show: needs("donations.manage") },
    { href: "/admin/settings", label: team.settings, icon: AdjustmentsHorizontalIcon, show: needs("settings.manage") },
  ];
  const row = "flex min-h-11 items-center gap-3 rounded-lg px-3 hover:bg-white/10";

  return (
    <div className="grid min-h-dvh bg-wash md:grid-cols-[240px_minmax(0,1fr)]">
      {open && <div className="fixed inset-0 z-40 bg-ink/60 md:hidden" onClick={() => setOpen(false)} />}
      <aside
        onKeyDown={(event) => event.key === "Escape" && setOpen(false)}
        className={`sticky top-0 flex h-dvh flex-col gap-0.5 overflow-auto bg-ink p-3 text-white max-md:fixed max-md:inset-y-0 max-md:start-0 max-md:z-50 max-md:w-64 ${open ? "" : "max-md:hidden"}`}
      >
        <div className="flex items-center justify-between pb-3 ps-2">
          <Logo href="/admin" />
          <CloseButton onClick={() => setOpen(false)} className="hover:bg-white/10 md:hidden" />
        </div>
        <nav aria-label={t.area} className="grid gap-0.5" onClick={() => setOpen(false)}>
          {items
            .filter((item) => me && item.show(me))
            .map(({ href, label, icon: Icon }) => (
              <Link key={href} href={href} aria-current={path === href || (href !== "/admin" && path.startsWith(`${href}/`)) ? "page" : undefined} className={`${row} aria-[current]:bg-white/15 aria-[current]:font-semibold`}>
                <Icon className="size-5 shrink-0" />
                {label}
              </Link>
            ))}
        </nav>
        <div className="mt-auto grid gap-0.5 pt-4">
          <LanguageButton className="gap-3 font-normal hover:bg-white/10" />
          <Link href="/" className={row}>
            <ArrowUturnLeftIcon className="size-5 shrink-0 rtl:-scale-x-100" />
            {t.back}
          </Link>
        </div>
      </aside>
      <div className="min-w-0">
        <button
          type="button"
          aria-label={s.menu}
          aria-expanded={open}
          onClick={() => setOpen(true)}
          className="absolute start-2 top-2.5 grid size-11 place-items-center rounded-lg hover:bg-wash md:hidden"
        >
          <Bars3Icon className="size-6" />
        </button>
        {children}
      </div>
    </div>
  );
}

type PageProps = { title: string; actions?: ReactNode; /** Who may use the page. The API checks this too. */ needs?: PermissionKey; children: ReactNode };

/** One admin page: a title bar and the content under it. */
export function AdminPage({ title, actions, needs, children }: PageProps) {
  const t = useMessages(adminMessages);
  const me = useSession();
  const allowed = !needs || can(me, needs);
  return (
    <>
      <header className="flex min-h-16 flex-wrap items-center gap-3 border-b border-line bg-paper px-5 py-2.5 max-md:ps-14 md:px-7">
        <h1 className="me-auto text-xl">{title}</h1>
        {allowed && actions}
      </header>
      <main id="main" className="p-4 pb-12 md:p-7">
        {allowed ? (
          children
        ) : (
          <EmptyState title={t.noPermission}>
            <p>{t.noAccessLead}</p>
          </EmptyState>
        )}
      </main>
    </>
  );
}
