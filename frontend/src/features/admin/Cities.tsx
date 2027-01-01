"use client";

import { PlusIcon } from "@heroicons/react/24/outline";
import { useRouter } from "next/navigation";
import { useState } from "react";
import { Button, ButtonLink } from "@/components/Button";
import { ConfirmDialog } from "@/components/ConfirmDialog";
import { Dialog } from "@/components/Dialog";
import { TextField } from "@/components/Field";
import { FormError } from "@/components/FormError";
import { EmptyState } from "@/components/EmptyState";
import { Marked, SearchField } from "@/components/SearchField";
import { Loading, LoadError } from "@/components/Status";
import { Table } from "@/components/Table";
import { useToast } from "@/components/Toast";
import { useErrorText } from "@/components/useErrorText";
import { hasOwnName } from "@/features/cities/cities";
import { useCityName } from "@/features/cities/useCityName";
import { can } from "@/lib/access";
import { api, ApiError } from "@/lib/api";
import { useFormat, useMessages } from "@/lib/i18n/client";
import { useSession } from "@/lib/session";
import type { City } from "@/lib/types";
import { matches } from "@/lib/text";
import { useApi } from "@/lib/useApi";
import { useFilter } from "@/lib/useFilter";
import { useSubmit } from "@/lib/useSubmit";
import { AdminPage } from "./AdminShell";
import { placeAdminMessages } from "./placeMessages";
import { isName, isSlug, slugFrom } from "./placeNames";
import { RenameDialog } from "./RenameDialog";
import { StatusBadge } from "./StatusBadge";

/** Where the neighbourhoods of a city are managed. */
const placesPath = (city: string) => `/admin/neighborhoods?city=${city}`;

export function Cities() {
  const me = useSession();
  const t = useMessages(placeAdminMessages);
  const format = useFormat();
  const nameOf = useCityName();
  const toast = useToast();
  const errorText = useErrorText();
  const { data: cities, error, reload } = useApi<City[]>("/cities");
  const [query, setQuery] = useFilter("q", "");
  const found = cities?.filter((city) => matches(query, city.name, city.slug, nameOf(city)));
  const [adding, setAdding] = useState(false);
  const [locking, setLocking] = useState<City | null>(null);
  const [renaming, setRenaming] = useState<City | null>(null);
  const [deleting, setDeleting] = useState<City | null>(null);

  async function open(city: City) {
    try {
      await api.patch(`/admin/cities/${city.id}`, { status: "open" });
      toast(t.opened(nameOf(city)));
    } catch (problem) {
      toast(errorText(problem));
    }
    reload();
  }

  return (
    <AdminPage
      title={t.cities}
      needs="cities.manage"
      actions={
        <Button size="sm" onClick={() => setAdding(true)}>
          <PlusIcon className="size-5" />
          {t.addCity}
        </Button>
      }
    >
      <SearchField label={t.search} value={query} onChange={setQuery} className="mb-4 sm:max-w-80" />
      {error ? (
        <LoadError error={error} retry={reload} />
      ) : !found ? (
        <Loading />
      ) : !found.length ? (
        <div className="card">
          <EmptyState title={t.noCity} />
        </div>
      ) : (
        <Table
          label={t.cities}
          head={
            <>
              <th scope="col">{t.name}</th>
              <th scope="col">{t.statusLabel}</th>
              <th scope="col">{t.openCount}</th>
              <th scope="col">
                <span className="sr-only">{t.actions}</span>
              </th>
            </>
          }
        >
          {found.map((city) => (
            <tr key={city.id}>
              <th scope="row">
                <Marked text={nameOf(city)} query={query} />
              </th>
              <td data-label={t.statusLabel}>
                <StatusBadge status={city.status} />
              </td>
              <td data-label={t.openCount}>{city.total_count ? t.openOf(format.number(city.open_count), format.number(city.total_count)) : t.noPlacesYet}</td>
              <td className="actions">
                <span className="flex flex-wrap justify-end gap-2">
                  {city.status === "open" ? (
                    <Button size="sm" variant="plain" aria-label={t.lockPlace(nameOf(city))} onClick={() => setLocking(city)}>
                      {t.lock}
                    </Button>
                  ) : (
                    <Button size="sm" variant="plain" disabled={!city.total_count} aria-label={t.openPlace(nameOf(city))} onClick={() => void open(city)}>
                      {t.open}
                    </Button>
                  )}
                  {can(me, "neighborhoods.manage", city.slug) && (
                    <ButtonLink size="sm" variant="plain" href={placesPath(city.slug)} aria-label={t.placesOf(nameOf(city))}>
                      {t.neighborhoods}
                    </ButtonLink>
                  )}
                  {!hasOwnName(city.slug) && (
                    <Button size="sm" variant="plain" aria-label={t.renamePlace(nameOf(city))} onClick={() => setRenaming(city)}>
                      {t.rename}
                    </Button>
                  )}
                  {!city.total_count && (
                    <Button size="sm" variant="plain" aria-label={t.deletePlace(nameOf(city))} onClick={() => setDeleting(city)}>
                      {t.delete}
                    </Button>
                  )}
                </span>
              </td>
            </tr>
          ))}
        </Table>
      )}
      {adding && <AddCity onClose={() => setAdding(false)} onAdded={reload} />}
      {locking && (
        <ConfirmDialog
          title={t.lockCity(nameOf(locking))}
          action={t.lock}
          onClose={() => setLocking(null)}
          onConfirm={async () => {
            await api.patch(`/admin/cities/${locking.id}`, { status: "locked" });
            toast(t.locked(nameOf(locking)));
            reload();
          }}
        >
          {t.lockCityLead}
        </ConfirmDialog>
      )}
      {renaming && (
        <RenameDialog
          name={renaming.name}
          exists={t.cityNameExists}
          onClose={() => setRenaming(null)}
          onSave={async (name) => {
            await api.patch(`/admin/cities/${renaming.id}`, { name });
            toast(t.renamed(name));
            reload();
          }}
        />
      )}
      {deleting && (
        <ConfirmDialog
          title={t.deleteTitle(nameOf(deleting))}
          action={t.delete}
          conflict={t.cityInUse}
          onClose={() => setDeleting(null)}
          onConfirm={async () => {
            await api.delete(`/admin/cities/${deleting.id}`);
            toast(t.deleted(nameOf(deleting)));
            reload();
          }}
        >
          {t.deleteLead}
        </ConfirmDialog>
      )}
    </AdminPage>
  );
}

function AddCity({ onClose, onAdded }: { onClose: () => void; onAdded: () => void }) {
  const t = useMessages(placeAdminMessages);
  const me = useSession();
  const router = useRouter();
  const toast = useToast();
  const errorText = useErrorText();
  const [name, setName] = useState("");
  const [typedSlug, setTypedSlug] = useState<string | null>(null);
  const [checked, setChecked] = useState(false);
  const slug = typedSlug ?? slugFrom(name);
  const nameWrong = !isName(name);
  const { busy, error, submit } = useSubmit(async () => {
    setChecked(true);
    if (nameWrong || !isSlug(slug)) return;
    await api.post("/admin/cities", { name: name.trim(), slug });
    toast(t.cityAdded);
    onAdded();
    onClose();
    // A city opens only with neighbourhoods, so they are the next step.
    if (can(me, "neighborhoods.manage", slug)) router.push(placesPath(slug));
  });
  const exists = error instanceof ApiError && error.code === "conflict";
  return (
    <Dialog title={t.addCity} onClose={onClose}>
      <form onSubmit={submit} noValidate className="grid gap-4">
        <TextField label={t.cityName} value={name} onChange={(e) => setName(e.target.value)} error={checked && nameWrong && t.nameError} />
        <TextField label={t.slug} hint={t.slugHint} dir="ltr" value={slug} onChange={(e) => setTypedSlug(e.target.value)} error={checked && !isSlug(slug) && t.slugError} />
        {Boolean(error) && <FormError>{exists ? t.cityExists : errorText(error)}</FormError>}
        <Button type="submit" disabled={busy} className="justify-self-start">
          {t.addCity}
        </Button>
      </form>
    </Dialog>
  );
}
