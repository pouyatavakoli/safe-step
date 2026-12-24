"use client";

import Link from "next/link";
import { useMemo, type ReactNode } from "react";
import { Badge } from "@/components/Badge";
import { Progress } from "@/components/Stats";
import { Loading, LoadError } from "@/components/Status";
import { findPlace, places } from "@/features/map/city";
import { usePlaceName } from "@/features/map/usePlaceName";
import { can } from "@/lib/access";
import { useFormat, useMessages } from "@/lib/i18n/client";
import { useSession } from "@/lib/session";
import type { Activity, MapArea, Stats } from "@/lib/types";
import { useApi } from "@/lib/useApi";
import { AdminPage } from "./AdminShell";
import { adminMessages } from "./messages";
import { moderationMessages } from "./moderationMessages";
import { useScopeName } from "./useScopeName";

export function Overview() {
  const t = useMessages(adminMessages);
  const me = useSession();
  return (
    <AdminPage title={t.overview}>
      <div className="grid gap-5">
        {can(me, "stats.view") && <Numbers />}
        <div className="grid items-start gap-5 xl:grid-cols-2">
          {can(me, "stats.view") && <LatestActions />}
          {can(me, "neighborhoods.manage") && <DistrictProgress />}
          <MyAccess />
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
    [t.bannedUsers, data.banned_users, can(me, "users.view") && "/admin/users"],
  ];
  return (
    <ul className="grid grid-cols-2 gap-4 xl:grid-cols-4">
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
  const nameOf = usePlaceName();
  const { data, error, reload } = useApi<Activity[]>("/admin/activity");

  /** Places are stored by their English name, and a group by its size. */
  function targetOf({ action, target }: Activity) {
    if (action !== "opened" && action !== "locked") return target;
    if (/^\d+$/.test(target)) return t.group(format.number(Number(target)));
    const place = places.find(({ en }) => en === target);
    return place ? nameOf(place.slug) : target;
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

function DistrictProgress() {
  const t = useMessages(moderationMessages);
  const format = useFormat();
  const { data, error, reload } = useApi<MapArea[]>("/admin/neighborhoods");
  const districts = useMemo(() => {
    const counts = new Map<number, { open: number; all: number }>();
    for (const { slug, status } of data ?? []) {
      const district = findPlace(slug)?.district;
      if (!district) continue;
      const count = counts.get(district) ?? { open: 0, all: 0 };
      counts.set(district, { open: count.open + Number(status === "open"), all: count.all + 1 });
    }
    return [...counts].sort(([a], [b]) => a - b);
  }, [data]);

  return (
    <Card title={t.progress}>
      {error ? (
        <LoadError error={error} retry={reload} />
      ) : !data ? (
        <Loading />
      ) : (
        <ul className="grid gap-x-8 sm:grid-cols-2">
          {districts.map(([district, { open, all }]) => (
            <li key={district} className="grid grid-cols-[84px_1fr_64px] items-center gap-3 py-1.5 text-sm">
              <span>{t.district(format.number(district))}</span>
              <Progress label={t.district(format.number(district))} value={open} max={all} />
              <span className="text-end text-muted">{t.of(format.number(open), format.number(all))}</span>
            </li>
          ))}
        </ul>
      )}
    </Card>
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
