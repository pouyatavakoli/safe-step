"use client";

import dynamic from "next/dynamic";
import { Suspense, useCallback, useMemo, useState, type ReactNode } from "react";
import { Button, ButtonLink } from "@/components/Button";
import { ConfirmDialog } from "@/components/ConfirmDialog";
import { EmptyState } from "@/components/EmptyState";
import { Select } from "@/components/Field";
import { Pager } from "@/components/Pager";
import { SearchField } from "@/components/SearchField";
import { Loading, LoadError } from "@/components/Status";
import { Table } from "@/components/Table";
import { useToast } from "@/components/Toast";
import { hasPlace } from "@/features/cities/cities";
import { useCity } from "@/features/cities/useCity";
import type { CityMap } from "@/features/map/city";
import { usePlaceName } from "@/features/map/usePlaceName";
import { ZoomButtons } from "@/features/map/ZoomButtons";
import { can } from "@/lib/access";
import { api } from "@/lib/api";
import { useFormat, useLocale, useMessages } from "@/lib/i18n/client";
import { useSession } from "@/lib/session";
import type { City, MapArea, PlaceStatus } from "@/lib/types";
import { useApi } from "@/lib/useApi";
import { useFilter } from "@/lib/useFilter";
import { AddPlaces } from "./AddPlaces";
import { AdminPage } from "./AdminShell";
import { placeAdminMessages } from "./placeMessages";
import { RenameDialog } from "./RenameDialog";
import { useAdminCity } from "./useAdminCity";
import { StatusBadge } from "./StatusBadge";
import { other, useSetStatus, type SetStatus } from "./useSetStatus";

const Board = dynamic(() => import("@/features/map/Board").then((module) => module.Board), {
  ssr: false,
  loading: () => (
    <div className="h-full bg-paper">
      <Loading fill />
    </div>
  ),
});
const pageSize = 15;

export function Neighborhoods() {
  const t = useMessages(placeAdminMessages);
  const { city, picker, error, reload } = useAdminCity("neighborhoods.manage");
  const [view, setView] = useState<"table" | "map">("table");

  return (
    <AdminPage
      title={t.neighborhoods}
      needs="neighborhoods.manage"
      actions={
        <>
          {picker}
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
        </>
      }
    >
      {error ? (
        <LoadError error={error} retry={reload} />
      ) : !city ? (
        <Loading />
      ) : (
        <Suspense fallback={<Loading />}>
          <CityPlaces key={city.slug} at={city} view={view} onCounts={reload} />
        </Suspense>
      )}
    </AdminPage>
  );
}

function CityPlaces({ at, view, onCounts }: { at: City; view: "table" | "map"; /** Called when the number of neighbourhoods has changed. */ onCounts: () => void }) {
  const t = useMessages(placeAdminMessages);
  const me = useSession();
  const { slug } = at;
  const { data: areas, error, reload } = useApi<MapArea[]>(`/admin/cities/${slug}/neighborhoods`);
  const city = useCity(slug, areas);
  const setStatus = useSetStatus(slug, reload);
  if (error) return <LoadError error={error} retry={reload} />;
  if (!areas) return <Loading />;
  const changed = () => {
    reload();
    onCounts();
  };
  const add = <AddPlaces city={slug} areas={areas} onAdded={changed} />;
  if (!areas.length) {
    return (
      <div className="card">
        <EmptyState title={t.noPlacesYet}>
          <p className="max-w-[44ch]">{t.noPlacesLead}</p>
          {add}
        </EmptyState>
      </div>
    );
  }
  const notice = at.status === "locked" && (
    <div className="mb-4 flex flex-wrap items-center gap-3 rounded-xl bg-warn-soft px-4 py-3 text-warn">
      <p className="flex-1 basis-64">{t.cityLocked}</p>
      {can(me, "cities.manage") && (
        <ButtonLink size="sm" variant="plain" href="/admin/cities">
          {t.toCities}
        </ButtonLink>
      )}
    </div>
  );
  if (view === "table") {
    return (
      <>
        {notice}
        <PlaceTable city={city} areas={areas} setStatus={setStatus} add={add} onChanged={changed} />
      </>
    );
  }
  return (
    <>
      {notice}
      <div className="mb-3 flex flex-wrap items-center justify-between gap-2.5">
        <p className="text-muted">{t.mapHint}</p>
        {add}
      </div>
      <div className="relative h-[calc(100dvh-190px)] min-h-96 overflow-hidden rounded-xl bg-teal">
        <Board
          managing
          city={city}
          areas={areas}
          label={t.mapLabel}
          onChoose={(place, open) => setStatus(areas.filter((area) => area.slug === place), open ? "locked" : "open")}
          controls={(camera) => <ZoomButtons camera={camera} className="absolute bottom-7 end-3" />}
        />
      </div>
    </>
  );
}

type TableProps = { city: CityMap; areas: MapArea[]; setStatus: SetStatus; /** The button that adds neighbourhoods. */ add: ReactNode; /** Called after a new name or a deletion. */ onChanged: () => void };

function PlaceTable({ city, areas, setStatus, add, onChanged }: TableProps) {
  const t = useMessages(placeAdminMessages);
  const format = useFormat();
  const locale = useLocale();
  const placeName = usePlaceName();
  const toast = useToast();
  const [renaming, setRenaming] = useState<MapArea | null>(null);
  const [deleting, setDeleting] = useState<MapArea | null>(null);
  const pathOf = (area: MapArea) => `/admin/cities/${city.slug}/neighborhoods/${area.id}`;
  const nameOf = useCallback((slug: string) => placeName({ city_slug: city.slug, neighborhood_slug: slug, neighborhood_name: city.find(slug)?.en }), [placeName, city]);
  const [query, setQuery] = useFilter("q", "");
  const [status, setStatusFilter] = useFilter<PlaceStatus | "">("status", "");
  const [districtText, setDistrict] = useFilter("district", "");
  const district = Number(districtText);
  const [wantedPage, setPage] = useState(0);
  const [picked, setPicked] = useState<ReadonlySet<number>>(new Set());

  const found = useMemo(() => {
    const named = query.trim() ? new Set(city.search(query).map((place) => place.slug)) : null;
    return areas
      .filter((area) => (!named || named.has(area.slug)) && (!status || area.status === status) && (!district || city.find(area.slug)?.district === district))
      .sort((a, b) => nameOf(a.slug).localeCompare(nameOf(b.slug), locale));
  }, [areas, query, status, district, nameOf, locale, city]);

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
        <SearchField label={t.search} value={query} onChange={filter(setQuery)} className="w-full sm:max-w-80" />
        <Select aria-label={t.statusLabel} value={status} onChange={(e) => filter(setStatusFilter)(e.target.value as PlaceStatus | "")} className="max-sm:flex-1">
          <option value="">{t.anyStatus}</option>
          <option value="open">{t.status.open}</option>
          <option value="locked">{t.status.locked}</option>
        </Select>
        {city.districts.length > 0 && <Select aria-label={t.district} value={districtText} onChange={(e) => filter(setDistrict)(e.target.value)} className="max-sm:flex-1">
          <option value="">{t.anyDistrict}</option>
          {city.districts.map((number) => (
            <option key={number} value={number}>
              {t.district} {format.number(number)}
            </option>
          ))}
        </Select>}
        <div className="ms-auto self-center max-sm:w-full">{add}</div>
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
          {allPicked && chosen.length < found.length && (
            <Button size="sm" variant="plain" onClick={() => pick(found.map((area) => area.id), true)}>
              {t.selectAll(format.number(found.length))}
            </Button>
          )}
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
                <th scope="col" className="pick" data-label={t.selectPage}>
                  <label className="-m-3 grid size-11 place-items-center">
                    <input type="checkbox" className={box} aria-label={t.selectPage} checked={allPicked} onChange={(e) => pick(rows.map((area) => area.id), e.target.checked)} />
                  </label>
                </th>
                <th scope="col">{t.name}</th>
                {city.districts.length > 0 && <th scope="col">{t.district}</th>}
                <th scope="col">{t.statusLabel}</th>
                <th scope="col">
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
                  <td className="pick">
                    <label className="-m-3 grid size-11 place-items-center">
                      <input type="checkbox" className={box} aria-label={name} checked={picked.has(area.id)} onChange={(e) => pick([area.id], e.target.checked)} />
                    </label>
                  </td>
                  <th scope="row">{name}</th>
                  {city.districts.length > 0 && <td data-label={t.district}>{format.number(city.find(area.slug)?.district ?? 0)}</td>}
                  <td data-label={t.statusLabel}>
                    <StatusBadge status={area.status} />
                  </td>
                  <td data-label={t.ratings}>{format.number(area.score?.rating_count ?? 0)}</td>
                  <td className="actions">
                    <span className="flex flex-wrap justify-end gap-2">
                      <Button size="sm" variant="plain" aria-label={isOpen ? t.lockPlace(name) : t.openPlace(name)} onClick={() => void setStatus([area], other(area.status))}>
                        {isOpen ? t.lock : t.open}
                      </Button>
                      {/* The site has its own names in two languages for the others, so a new name would not show. */}
                      {!hasPlace({ city_slug: city.slug, neighborhood_slug: area.slug }) && (
                        <Button size="sm" variant="plain" aria-label={t.renamePlace(name)} onClick={() => setRenaming(area)}>
                          {t.rename}
                        </Button>
                      )}
                      <Button size="sm" variant="plain" aria-label={t.deletePlace(name)} onClick={() => setDeleting(area)}>
                        {t.delete}
                      </Button>
                    </span>
                  </td>
                </tr>
              );
            })}
          </Table>
          <Pager page={page} pages={pages} onPage={setPage} total={t.total(found.length, format.number(found.length))} />
        </>
      )}
      {renaming && (
        <RenameDialog
          name={nameOf(renaming.slug)}
          exists={t.placeNameExists}
          onClose={() => setRenaming(null)}
          onSave={async (name) => {
            await api.patch(pathOf(renaming), { name });
            toast(t.renamed(name));
            onChanged();
          }}
        />
      )}
      {deleting && (
        <ConfirmDialog
          title={t.deleteTitle(nameOf(deleting.slug))}
          action={t.delete}
          conflict={t.placeInUse}
          onClose={() => setDeleting(null)}
          onConfirm={async () => {
            await api.delete(pathOf(deleting));
            toast(t.deleted(nameOf(deleting.slug)));
            onChanged();
          }}
        >
          {t.deleteLead}
        </ConfirmDialog>
      )}
    </>
  );
}
