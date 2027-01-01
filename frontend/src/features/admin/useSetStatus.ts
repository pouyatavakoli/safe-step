"use client";

import { useToast } from "@/components/Toast";
import { useErrorText } from "@/components/useErrorText";
import { usePlaceName } from "@/features/map/usePlaceName";
import { api } from "@/lib/api";
import { useFormat, useMessages } from "@/lib/i18n/client";
import type { MapArea, PlaceStatus } from "@/lib/types";
import { placeAdminMessages } from "./placeMessages";

export const other = (status: PlaceStatus): PlaceStatus => (status === "open" ? "locked" : "open");
export type SetStatus = (areas: MapArea[], status: PlaceStatus) => Promise<void>;

/** Opens or locks places, and offers to undo it. */
export function useSetStatus(city: string, reload: () => void): SetStatus {
  const t = useMessages(placeAdminMessages);
  const format = useFormat();
  const nameOf = usePlaceName();
  const toast = useToast();
  const errorText = useErrorText();

  return async function setStatus(areas, status) {
    // Undo must not touch the places that already had this status.
    const changed = areas.filter((area) => area.status !== status);
    if (!changed.length) return;
    const send = (next: PlaceStatus) => api.patch(`/admin/cities/${city}/neighborhoods`, { ids: changed.map((area) => area.id), status: next });
    try {
      await send(status);
      const what = changed.length === 1 ? nameOf({ city_slug: city, neighborhood_slug: changed[0]!.slug, neighborhood_name: changed[0]!.name }) : t.many(format.number(changed.length));
      toast({
        text: status === "open" ? t.opened(what) : t.locked(what),
        action: {
          label: t.undo,
          run: () =>
            void send(other(status))
              .catch((error) => toast(errorText(error)))
              .finally(reload),
        },
      });
    } catch (error) {
      toast(errorText(error));
    }
    reload();
  };
}
