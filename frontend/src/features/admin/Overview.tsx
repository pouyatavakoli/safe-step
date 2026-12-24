"use client";

import { Badge } from "@/components/Badge";
import { useMessages } from "@/lib/i18n/client";
import { useSession } from "@/lib/session";
import { AdminPage } from "./AdminShell";
import { adminMessages } from "./messages";

export function Overview() {
  const t = useMessages(adminMessages);
  return (
    <AdminPage title={t.overview}>
      <MyAccess />
    </AdminPage>
  );
}

function MyAccess() {
  const t = useMessages(adminMessages);
  const me = useSession();
  if (!me) return null;
  return (
    <section className="card max-w-2xl">
      <h2 className="flex items-center gap-3 text-lg">
        {t.role} <Badge tone="ok">{t.roles[me.role]}</Badge>
      </h2>
      <h3 className="mt-4 text-[15px]">{t.permissions}</h3>
      {me.permissions.length ? (
        <ul className="mt-1 divide-y divide-line">
          {me.permissions.map(({ id, key, city_id }) => (
            <li key={id} className="flex justify-between gap-4 py-2 text-[15px]">
              {t.permission[key]}
              <span className="text-muted">{city_id === null ? t.everywhere : (t.cityNames[city_id] ?? city_id)}</span>
            </li>
          ))}
        </ul>
      ) : (
        <p className="text-muted">{t.noPermissions}</p>
      )}
    </section>
  );
}
