"use client";

import dynamic from "next/dynamic";
import { useMemo, useState } from "react";
import { Button } from "@/components/Button";
import { EmptyState } from "@/components/EmptyState";
import { inputClass } from "@/components/Field";
import { Pager } from "@/components/Pager";
import { Loading, LoadError } from "@/components/Status";
import { Table } from "@/components/Table";
import { useToast } from "@/components/Toast";
import { useErrorText } from "@/components/useErrorText";
import { findPlace, searchPlaces } from "@/features/map/city";
import { usePlaceName } from "@/features/map/usePlaceName";
import { ZoomButtons } from "@/features/map/ZoomButtons";
import { api } from "@/lib/api";
import { useFormat, useLocale, useMessages } from "@/lib/i18n/client";
import type { MapArea, PlaceStatus } from "@/lib/types";
import { useApi } from "@/lib/useApi";
import { AdminPage } from "./AdminShell";
import { placeAdminMessages } from "./placeMessages";
import { StatusBadge } from "./StatusBadge";

const Board = dynamic(() => import("@/features/map/Board").then((module) => module.Board), {
  ssr: false,
  loading: () => (
    <div className="h-full bg-paper">
      <Loading />
    </div>
  ),
});
const pageSize = 15;
const districts = Array.from({ length: 22 }, (_, i) => i + 1);
const other = (status: PlaceStatus): PlaceStatus => (status === "open" ? "locked" : "open");

export function Neighborhoods() {
  const t = useMessages(placeAdminMessages);
  const { data: areas, error, reload } = useApi<MapArea[]>("/admin/neighborhoods");
  const [view, setView] = useState<"table" | "map">("table");
  const setStatus = useSetStatus(reload);

  return (
    <AdminPage
      title={t.neighborhoods}
      needs="neighborhoods.manage"
      actions={
        <div role="group" aria-label={t.view} className="flex rounded-lg border border-line p-1">
          {(["table", "map"] as const).map((key) => (
            <button
              key={key}
              type="button"
              aria-pressed={view === key}
              onClick={() => setView(key)}
              className="min-h-9 rounded-md px-4 text-[15px] font-semibold hover:bg-wash aria-pressed:bg-ink aria-pressed:text-white"
            >
              {t[key]}
            </button>
          ))}
        </div>
      }
    >
      {error ? (
        <LoadError error={error} retry={reload} />
      ) : !areas ? (
        <Loading />
      ) : view === "table" ? (
        <PlaceTable areas={areas} setStatus={setStatus} />
      ) : (
        <>
          <p className="mb-3 text-muted">{t.mapHint}</p>
          <div className="relative h-[calc(100dvh-190px)] min-h-96 overflow-hidden rounded-xl bg-teal">
            <Board
              managing
              areas={areas}
              label={t.mapLabel}
              onChoose={(slug, open) => setStatus(areas.filter((area) => area.slug === slug), open ? "locked" : "open")}
              controls={(camera) => <ZoomButtons camera={camera} className="absolute bottom-7 end-3" />}
            />
          </div>
        </>
      )}
    </AdminPage>
  );
}

type SetStatus = (areas: MapArea[], status: PlaceStatus) => Promise<void>;

/** Opens or locks places, and offers to undo it. */
function useSetStatus(reload: () => void): SetStatus {
  const t = useMessages(placeAdminMessages);
  const format = useFormat();
  const nameOf = usePlaceName();
  const toast = useToast();
  const errorText = useErrorText();

  return async function setStatus(areas, status) {
    // Undo must not touch the places that already had this status.
    const changed = areas.filter((area) => area.status !== status);
    if (!changed.length) return;
    const send = (next: PlaceStatus) => api.patch("/admin/neighborhoods", { ids: changed.map((area) => area.id), status: next });
    try {
      await send(status);
      const what = changed.length === 1 ? nameOf(changed[0]!.slug) : t.many(format.number(changed.length));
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

function PlaceTable({ areas, setStatus }: { areas: MapArea[]; setStatus: SetStatus }) {
  const t = useMessages(placeAdminMessages);
  const format = useFormat();
  const locale = useLocale();
  const nameOf = usePlaceName();
  const [query, setQuery] = useState("");
  const [status, setStatusFilter] = useState<PlaceStatus | "">("");
  const [district, setDistrict] = useState(0);
  const [wantedPage, setPage] = useState(0);
  const [picked, setPicked] = useState<ReadonlySet<number>>(new Set());

  const found = useMemo(() => {
    const named = query.trim() ? new Set(searchPlaces(query).map((place) => place.slug)) : null;
    return areas
      .filter((area) => (!named || named.has(area.slug)) && (!status || area.status === status) && (!district || findPlace(area.slug)?.district === district))
      .sort((a, b) => nameOf(a.slug).localeCompare(nameOf(b.slug), locale));
  }, [areas, query, status, district, nameOf, locale]);

  const pages = Math.max(1, Math.ceil(found.length / pageSize));
  const page = Math.min(wantedPage, pages - 1);
  const rows = found.slice(page * pageSize, (page + 1) * pageSize);
  // Only what the filters show can be changed, so nothing hidden changes by surprise.
  const chosen = found.filter((area) => picked.has(area.id));
  const allPicked = rows.length > 0 && rows.every((area) => picked.has(area.id));

  function pick(ids: number[], on: boolean) {
    const next = new Set(picked);
    for (const id of ids) if (on) next.add(id); else next.delete(id);
    setPicked(next);
  }
  function changeChosen(next: PlaceStatus) {
    setPicked(new Set());
    void setStatus(chosen, next);
  }
  const filter = <T,>(set: (value: T) => void) => (value: T) => {
    set(value);
    setPage(0);
  };
  const box = "size-5 accent-teal";

  return (
    <>
      <div className="mb-4 flex flex-wrap gap-2.5">
        <input type="search" aria-label={t.search} placeholder={t.search} value={query} onChange={(e) => filter(setQuery)(e.target.value)} className={`${inputClass} sm:max-w-64`} />
        <select aria-label={t.statusLabel} value={status} onChange={(e) => filter(setStatusFilter)(e.target.value as PlaceStatus | "")} className={`${inputClass} !w-auto max-sm:flex-1`}>
          <option value="">{t.anyStatus}</option>
          <option value="open">{t.status.open}</option>
          <option value="locked">{t.status.locked}</option>
        </select>
        <select aria-label={t.district} value={district} onChange={(e) => filter(setDistrict)(Number(e.target.value))} className={`${inputClass} !w-auto max-sm:flex-1`}>
          <option value={0}>{t.anyDistrict}</option>
          {districts.map((number) => (
            <option key={number} value={number}>
              {t.district} {format.number(number)}
            </option>
          ))}
        </select>
      </div>

      {chosen.length > 0 && (
        <div className="mb-3 flex flex-wrap items-center gap-2 rounded-xl border border-teal bg-paper px-4 py-2">
          <strong className="me-2" role="status">
            {t.selected(format.number(chosen.length))}
          </strong>
          <Button size="sm" onClick={() => changeChosen("open")}>
            {t.openSelected}
          </Button>
          <Button size="sm" variant="plain" onClick={() => changeChosen("locked")}>
            {t.lockSelected}
          </Button>
          <Button size="sm" variant="plain" onClick={() => setPicked(new Set())}>
            {t.clear}
          </Button>
        </div>
      )}

      {rows.length === 0 ? (
        <div className="card">
          <EmptyState title={t.none} />
        </div>
      ) : (
        <>
          <Table
            label={t.neighborhoods}
            head={
              <>
                <th scope="col">
                  <label className="-m-3 grid size-11 place-items-center">
                    <input type="checkbox" className={box} aria-label={t.selectPage} checked={allPicked} onChange={(e) => pick(rows.map((area) => area.id), e.target.checked)} />
                  </label>
                </th>
                <th scope="col">{t.name}</th>
                <th scope="col">{t.district}</th>
                <th scope="col">{t.statusLabel}</th>
                <th scope="col" className="max-sm:hidden">
                  {t.ratings}
                </th>
                <th scope="col">
                  <span className="sr-only">{t.actions}</span>
                </th>
              </>
            }
          >
            {rows.map((area) => {
              const name = nameOf(area.slug);
              const isOpen = area.status === "open";
              return (
                <tr key={area.id}>
                  <td>
                    <label className="-m-3 grid size-11 place-items-center">
                      <input type="checkbox" className={box} aria-label={name} checked={picked.has(area.id)} onChange={(e) => pick([area.id], e.target.checked)} />
                    </label>
                  </td>
                  <th scope="row">{name}</th>
                  <td>{format.number(findPlace(area.slug)?.district ?? 0)}</td>
                  <td>
                    <StatusBadge status={area.status} />
                  </td>
                  <td className="max-sm:hidden">{format.number(area.score?.rating_count ?? 0)}</td>
                  <td className="text-end">
                    <Button size="sm" variant="plain" aria-label={isOpen ? t.lockPlace(name) : t.openPlace(name)} onClick={() => void setStatus([area], other(area.status))}>
                      {isOpen ? t.lock : t.open}
                    </Button>
                  </td>
                </tr>
              );
            })}
          </Table>
          <Pager page={page} pages={pages} onPage={setPage} total={t.total(found.length, format.number(found.length))} />
        </>
      )}
    </>
  );
}
