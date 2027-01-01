"use client";

import Link from "next/link";
import { Suspense, useMemo, type ReactNode } from "react";
import { Badge } from "@/components/Badge";
import { Progress } from "@/components/Stats";
import { Loading, LoadError } from "@/components/Status";
import { useCity } from "@/features/cities/useCity";
import { useCityName } from "@/features/cities/useCityName";
import { useFullPlaceName } from "@/features/map/usePlaceName";
import { can } from "@/lib/access";
import { useFormat, useMessages } from "@/lib/i18n/client";
import { useSession } from "@/lib/session";
import type { Activity, MapArea, Stats } from "@/lib/types";
import { useApi } from "@/lib/useApi";
import { AdminPage } from "./AdminShell";
import { adminMessages } from "./messages";
import { moderationMessages } from "./moderationMessages";
import { useAdminCity } from "./useAdminCity";
import { useScopeName } from "./useScopeName";

export function Overview() {
  const t = useMessages(adminMessages);
  const me = useSession();
  return (
    <AdminPage title={t.overview}>
      <div className="grid gap-5">
        {can(me, "stats.view") && <Numbers />}
        {/* Two stacks, so that a short card leaves no hole. On a narrow screen the progress stands between the other two. */}
        <div className={`grid items-start gap-5 ${can(me, "neighborhoods.manage") ? "xl:grid-cols-2" : ""}`}>
          <div className="grid gap-5 max-xl:contents">
            {can(me, "stats.view") && <LatestActions />}
            <div className="max-xl:order-3">
              <MyAccess />
            </div>
          </div>
          {can(me, "neighborhoods.manage") && <CityProgress />}
        </div>
      </div>
    </AdminPage>
  );
}

function Numbers() {
  const t = useMessages(moderationMessages);
  const format = useFormat();
  const me = useSession();
  const { data, error, reload } = useApi<Stats>("/admin/stats");
  if (error) return <LoadError error={error} retry={reload} />;
  if (!data) return <Loading />;
  const cards: [label: string, value: number, href: string | false][] = [
    [t.openReports, data.open_reports, can(me, "reports.review") && "/admin/reports"],
    [t.waiting, data.pending_applications, me?.role === "owner" && "/admin/team"],
    [t.openPlaces, data.open_neighborhoods, can(me, "neighborhoods.manage") && "/admin/neighborhoods"],
    [t.bannedUsers, data.banned_users, can(me, "users.view") && "/admin/users?status=banned"],
  ];
  return (
    <ul className="grid grid-cols-2 gap-4 lg:grid-cols-4">
      {cards.map(([label, value, href]) => {
        const content = (
          <>
            <span className="block text-[15px] text-muted">{label}</span>
            <strong className="font-display text-4xl">{format.number(value)}</strong>
          </>
        );
        return (
          <li key={label}>
            {href ? (
              <Link href={href} className="card block h-full hover:border-teal">
                {content}
              </Link>
            ) : (
              <div className="card h-full">{content}</div>
            )}
          </li>
        );
      })}
    </ul>
  );
}

const Card = ({ title, children }: { title: ReactNode; children: ReactNode }) => (
  <section className="card">
    <h2 className="mb-2 text-lg">{title}</h2>
    {children}
  </section>
);

function LatestActions() {
  const t = useMessages(moderationMessages);
  const format = useFormat();
  const nameOf = useFullPlaceName();
  const { data, error, reload } = useApi<Activity[]>("/admin/activity");

  /** A group of places is stored by its size. */
  function targetOf(item: Activity) {
    if (item.action !== "opened" && item.action !== "locked" && item.action !== "added") return item.target;
    if (/^\d+$/.test(item.target)) return t.group(format.number(Number(item.target)));
    return item.place ? nameOf({ ...item.place, neighborhood_name: item.target }) : item.target;
  }

  return (
    <Card title={t.latest}>
      {error ? (
        <LoadError error={error} retry={reload} />
      ) : !data ? (
        <Loading />
      ) : data.length ? (
        <ul className="divide-y divide-line">
          {data.map((item) => (
            <li key={item.id} className="flex justify-between gap-4 py-2.5 text-[15px]">
              <span className="min-w-0 [overflow-wrap:anywhere]">{t.did[item.action](item.actor, targetOf(item))}</span>
              <time dateTime={item.created_at} className="shrink-0 text-sm text-muted">
                {format.date(item.created_at)}
              </time>
            </li>
          ))}
        </ul>
      ) : (
        <p className="text-muted">{t.noActivity}</p>
      )}
    </Card>
  );
}

/** How many neighbourhoods are open in each district, or in the whole city when it has no districts. */
function CityProgress() {
  const t = useMessages(moderationMessages);
  const { city, picker, error, reload } = useAdminCity("neighborhoods.manage");
  return (
    <Card title={t.progress}>
      {picker && <div className="mb-3">{picker}</div>}
      {error ? (
        <LoadError error={error} retry={reload} />
      ) : !city ? (
        <Loading />
      ) : (
        <Suspense fallback={<Loading />}>
          <Districts key={city.slug} slug={city.slug} name={city.name} />
        </Suspense>
      )}
    </Card>
  );
}

function Districts({ slug, name }: { slug: string; name: string }) {
  const t = useMessages(moderationMessages);
  const format = useFormat();
  const city = useCity(slug);
  const cityName = useCityName()({ slug, name });
  const { data, error, reload } = useApi<MapArea[]>(`/admin/cities/${slug}/neighborhoods`);
  const rows = useMemo(() => {
    const counts = new Map<number, { open: number; all: number }>();
    for (const area of data ?? []) {
      const district = city.find(area.slug)?.district ?? 0;
      const count = counts.get(district) ?? { open: 0, all: 0 };
      counts.set(district, { open: count.open + Number(area.status === "open"), all: count.all + 1 });
    }
    return [...counts].sort(([a], [b]) => a - b);
  }, [data, city]);
  if (error) return <LoadError error={error} retry={reload} />;
  if (!data) return <Loading />;
  if (!data.length) return <p className="text-muted">{t.noPlaces}</p>;
  return (
    <ul className="grid gap-x-8 sm:grid-cols-2">
      {rows.map(([district, { open, all }]) => {
        const label = district ? t.district(format.number(district)) : cityName;
        return (
          <li key={district} className="grid grid-cols-[84px_1fr_64px] items-center gap-3 py-1.5 text-sm">
            <span>{label}</span>
            <Progress label={label} value={open} max={all} />
            <span className="text-end text-muted">{t.of(format.number(open), format.number(all))}</span>
          </li>
        );
      })}
    </ul>
  );
}

function MyAccess() {
  const t = useMessages(adminMessages);
  const me = useSession();
  const scopeName = useScopeName(me?.permissions ?? []);
  if (!me) return null;
  return (
    <Card
      title={
        <span className="flex items-center gap-3">
          {t.role} <Badge tone="ok">{t.roles[me.role]}</Badge>
        </span>
      }
    >
      <h3 className="text-[15px]">{t.permissions}</h3>
      {me.permissions.length ? (
        <ul className="mt-1 divide-y divide-line">
          {me.permissions.map((permission) => (
            <li key={permission.id} className="flex justify-between gap-4 py-2 text-[15px]">
              {t.permission[permission.key]}
              <span className="text-muted">{scopeName(permission)}</span>
            </li>
          ))}
        </ul>
      ) : (
        <p className="text-muted">{t.noPermissions}</p>
      )}
    </Card>
  );
}
