"use client";

import { LockClosedIcon, LockOpenIcon } from "@heroicons/react/24/outline";
import { useState } from "react";
import { Button } from "@/components/Button";
import { usePlaceName } from "@/features/map/usePlaceName";
import { useMessages } from "@/lib/i18n/client";
import type { MapArea } from "@/lib/types";
import { placeAdminMessages } from "./placeMessages";
import { StatusBadge } from "./StatusBadge";
import { other, useSetStatus } from "./useSetStatus";

type Props = { city: string; area: MapArea; /** Called when the status has changed. */ onChanged: () => void };

/** Opens or locks one neighbourhood, where the admin sees it. The server checks the permission again. */
function StatusButton({ city, area, onChanged }: Props) {
  const t = useMessages(placeAdminMessages);
  const name = usePlaceName()({ city_slug: city, neighborhood_slug: area.slug, neighborhood_name: area.name });
  const setStatus = useSetStatus(city, onChanged);
  const [busy, setBusy] = useState(false);
  const open = area.status === "open";
  const Icon = open ? LockClosedIcon : LockOpenIcon;
  return (
    <Button variant={open ? "plain" : "primary"} aria-label={open ? t.lockPlace(name) : t.openPlace(name)} disabled={busy} onClick={() => {
      setBusy(true);
      void setStatus([area], other(area.status)).finally(() => setBusy(false));
    }}>
      <Icon className="size-5" />
      {open ? t.lock : t.open}
    </Button>
  );
}

/** The card on the map while an admin opens and locks tiles. */
export function EditCard({ city, area, onChanged, onDone }: Omit<Props, "area"> & { area?: MapArea; onDone: () => void }) {
  const t = useMessages(placeAdminMessages);
  const nameOf = usePlaceName();
  return (
    <section aria-label={t.editing} className="absolute inset-x-3 top-[68px] z-10 flex flex-wrap items-center gap-x-3 gap-y-2 rounded-xl border border-teal bg-paper p-3 md:end-auto md:start-5 md:top-[76px] md:w-96">
      <div className="min-w-0 flex-1 basis-32" aria-live="polite">
        {area ? (
          <>
            <strong className="me-2 [overflow-wrap:anywhere]">{nameOf({ city_slug: city, neighborhood_slug: area.slug, neighborhood_name: area.name })}</strong>
            <StatusBadge status={area.status} />
          </>
        ) : (
          <span>{t.mapHint}</span>
        )}
      </div>
      <div className="flex gap-2">
        {area && <StatusButton key={area.id} city={city} area={area} onChanged={onChanged} />}
        <Button variant="plain" onClick={onDone}>
          {t.done}
        </Button>
      </div>
    </section>
  );
}

/** The same button inside the panel of a neighbourhood. */
export function PanelStatus(props: Props) {
  const t = useMessages(placeAdminMessages);
  return (
    <div className="mb-4 flex items-center justify-between gap-3 rounded-lg border border-teal px-4 py-2">
      <span className="flex flex-wrap items-center gap-2 text-sm text-muted">
        {t.onlyAdmins} <StatusBadge status={props.area.status} />
      </span>
      <StatusButton {...props} />
    </div>
  );
}
