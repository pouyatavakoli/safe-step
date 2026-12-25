"use client";

import { useState } from "react";
import { Badge } from "@/components/Badge";
import { Button } from "@/components/Button";
import { ConfirmDialog } from "@/components/ConfirmDialog";
import { Dialog } from "@/components/Dialog";
import { EmptyState } from "@/components/EmptyState";
import { TextArea, TextField } from "@/components/Field";
import { FormError } from "@/components/FormError";
import { shared } from "@/components/messages";
import { Pager } from "@/components/Pager";
import { StatList } from "@/components/Stats";
import { SearchField } from "@/components/SearchField";
import { Loading, LoadError } from "@/components/Status";
import { Table } from "@/components/Table";
import { useToast } from "@/components/Toast";
import { useErrorText } from "@/components/useErrorText";
import { careMessages } from "@/features/cats/careMessages";
import { CatPicture } from "@/features/cats/CatArt";
import { catMessages } from "@/features/cats/messages";
import { catNamePattern, daysUntil, maxCatName } from "@/features/cats/rules";
import { useFullPlaceName } from "@/features/map/usePlaceName";
import { can } from "@/lib/access";
import { api } from "@/lib/api";
import { useFormat, useMessages } from "@/lib/i18n/client";
import { wholeNumber } from "@/lib/i18n/digits";
import { useSession } from "@/lib/session";
import type { AdminCat, CatShop, Income, Page } from "@/lib/types";
import { useApi } from "@/lib/useApi";
import { useDelayed } from "@/lib/useDelayed";
import { useFilter } from "@/lib/useFilter";
import { useSubmit } from "@/lib/useSubmit";
import { AdminPage } from "./AdminShell";

const pageSize = 20;
const leastPrice = 1000;

export function CatsAdmin() {
  const t = useMessages(careMessages);
  const allowed = can(useSession(), "donations.manage");
  return (
    <AdminPage title={t.admin} needs="donations.manage">
      {allowed && (
        <div className="grid grid-cols-[minmax(0,1fr)] gap-7">
          <Money />
          <AllCats />
          <Prices />
        </div>
      )}
    </AdminPage>
  );
}

function Money() {
  const t = useMessages(careMessages);
  const format = useFormat();
  const { data, error, reload } = useApi<Income>("/admin/income");
  if (error) return <LoadError error={error} retry={reload} />;
  if (!data) return <Loading />;
  return (
    <div className="card">
      <StatList
        items={[
          [t.thisMonth, format.number(data.this_month)],
          [t.total, format.number(data.total)],
          [t.fromGifts, format.number(data.gifts)],
          [t.catsNow, format.number(data.cats)],
        ]}
      />
    </div>
  );
}

function AllCats() {
  const t = useMessages(careMessages);
  const format = useFormat();
  const nameOf = useFullPlaceName();
  const toast = useToast();
  const [query, setQuery] = useFilter("q", "");
  const search = useDelayed(query.trim());
  const [page, setPage] = useState(0);
  const [open, setOpen] = useState<{ cat: AdminCat; what: "rename" | "hide" | "unhide" } | null>(null);
  const { data, error, reload } = useApi<Page<AdminCat>>(`/admin/cats?query=${encodeURIComponent(search)}&limit=${pageSize}&offset=${page * pageSize}`);
  const close = () => setOpen(null);
  async function change(cat: AdminCat, changes: Record<string, unknown>) {
    await api.patch(`/admin/cats/${cat.id}`, changes);
    toast(t.done);
    reload();
  }
  const field = (
    <SearchField
      label={t.search}
      value={query}
      onChange={(text) => {
        setQuery(text);
        setPage(0);
      }}
      className="mb-4 sm:max-w-80"
    />
  );
  if (error || !data || !data.items.length) {
    return (
      <section>
        {field}
        {error ? (
          <LoadError error={error} retry={reload} />
        ) : !data ? (
          <Loading />
        ) : (
          <div className="card">
            <EmptyState title={search ? t.noMatch : t.noneYet} />
          </div>
        )}
      </section>
    );
  }
  return (
    <section>
      {field}
      <Table
        label={t.cat}
        head={
          <>
            {[t.cat, t.place, t.person, t.paid, t.lastDay, t.status].map((label) => (
              <th key={label} scope="col">
                {label}
              </th>
            ))}
            <th scope="col">
              <span className="sr-only">{t.actions}</span>
            </th>
          </>
        }
      >
        {data.items.map((cat) => (
          <tr key={cat.id}>
            <th scope="row">
              <span className="flex items-center gap-3">
                <CatPicture breed={cat.breed} activity={cat.activity} className="h-9 w-11" />
                <bdi>{cat.name}</bdi>
              </span>
            </th>
            <td>{nameOf(cat)}</td>
            <td>
              <bdi>{cat.owner?.display_name ?? "–"}</bdi>
              {cat.anonymous && <span className="block text-sm text-muted">{t.asksUnnamed}</span>}
            </td>
            <td>{format.number(cat.paid)}</td>
            <td>{format.date(cat.ends_at!)}</td>
            <td>
              {cat.hidden_reason !== null ? <Badge tone="bad">{t.hidden}</Badge> : daysUntil(cat.ends_at!) ? <Badge tone="ok">{t.shown}</Badge> : <Badge>{t.gone}</Badge>}
            </td>
            <td>
              <span className="flex justify-end gap-2">
                <Button size="sm" variant="plain" aria-label={t.renameOf(cat.name)} onClick={() => setOpen({ cat, what: "rename" })}>
                  {t.rename}
                </Button>
                {cat.hidden_reason === null ? (
                  <Button size="sm" variant="plain" aria-label={t.hideOf(cat.name)} onClick={() => setOpen({ cat, what: "hide" })}>
                    {t.hide}
                  </Button>
                ) : (
                  <Button size="sm" variant="plain" aria-label={t.unhideOf(cat.name)} onClick={() => setOpen({ cat, what: "unhide" })}>
                    {t.unhide}
                  </Button>
                )}
              </span>
            </td>
          </tr>
        ))}
      </Table>
      <Pager page={page} pages={Math.max(1, Math.ceil(data.total / pageSize))} onPage={setPage} total={t.count(format.number(data.total))} />
      {open?.what === "unhide" && (
        <ConfirmDialog title={t.unhideOf(open.cat.name)} action={t.unhide} onClose={close} onConfirm={() => change(open.cat, { hidden: false })}>
          <p dir="auto">{open.cat.hidden_reason}</p>
          <p className="text-muted">{t.unhideLead}</p>
        </ConfirmDialog>
      )}
      {open && open.what !== "unhide" && <EditDialog cat={open.cat} what={open.what} onClose={close} onSave={(changes) => change(open.cat, changes)} />}
    </section>
  );
}

function EditDialog({ cat, what, onClose, onSave }: { cat: AdminCat; what: "rename" | "hide"; onClose: () => void; onSave: (changes: Record<string, unknown>) => Promise<void> }) {
  const t = useMessages(careMessages);
  const c = useMessages(catMessages);
  const errorText = useErrorText();
  const [text, setText] = useState(what === "rename" ? cat.name : "");
  const [checked, setChecked] = useState(false);
  const wrong = what === "rename" ? !catNamePattern.test(text.trim()) : !text.trim() || [...text.trim()].length > 300;
  const { busy, error, submit } = useSubmit(async () => {
    setChecked(true);
    if (wrong) return;
    await onSave(what === "rename" ? { name: text.trim() } : { hidden: true, reason: text.trim() });
    onClose();
  });
  return (
    <Dialog title={what === "rename" ? t.renameOf(cat.name) : t.hideOf(cat.name)} onClose={onClose}>
      <form onSubmit={submit} noValidate className="grid gap-4">
        {what === "rename" ? (
          <TextField label={t.newName} dir="auto" maxLength={maxCatName} value={text} onChange={(event) => setText(event.target.value)} error={checked && wrong && c.nameError} />
        ) : (
          <>
            <p className="text-muted">{t.hideLead}</p>
            <TextArea label={t.reason} dir="auto" value={text} onChange={(event) => setText(event.target.value)} error={checked && wrong && t.reasonError} />
          </>
        )}
        <FormError>{error ? errorText(error) : null}</FormError>
        <Button type="submit" disabled={busy} className="justify-self-start">
          {what === "rename" ? t.rename : t.hide}
        </Button>
      </form>
    </Dialog>
  );
}

function Prices() {
  const { data, error, reload } = useApi<CatShop>("/cats/shop");
  if (error) return <LoadError error={error} retry={reload} />;
  return data ? <PriceForm cats={data.cats} /> : <Loading />;
}

function PriceForm({ cats }: { cats: CatShop["cats"] }) {
  const t = useMessages(careMessages);
  const c = useMessages(catMessages);
  const s = useMessages(shared);
  const format = useFormat();
  const toast = useToast();
  const errorText = useErrorText();
  const [saved, setSaved] = useState(Object.fromEntries(cats.map((cat) => [cat.breed, cat.weekly_price])));
  const [typed, setTyped] = useState(Object.fromEntries(cats.map((cat) => [cat.breed, String(cat.weekly_price)])));
  const wrong = (breed: string) => (wholeNumber(typed[breed]!) ?? 0) < leastPrice;
  const changed = cats.map((cat) => cat.breed).filter((breed) => wholeNumber(typed[breed]!) !== saved[breed]);
  const { busy, error, submit } = useSubmit(async () => {
    if (changed.some(wrong)) return;
    // One at a time, so that after a failure the form still knows which ones are saved.
    for (const breed of changed) {
      const price = wholeNumber(typed[breed]!)!;
      await api.put(`/admin/cats/prices/${breed}`, { weekly_price: price });
      setSaved((now) => ({ ...now, [breed]: price }));
    }
    toast(t.pricesSaved);
  });
  return (
    <form onSubmit={submit} noValidate className="card grid gap-4">
      <div>
        <h2 className="text-xl">{t.prices}</h2>
        <p className="text-muted">{t.pricesLead}</p>
      </div>
      <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-4">
        {cats.map(({ breed }) => (
          <TextField key={breed} label={c.breeds[breed].name} inputMode="numeric" dir="ltr" autoComplete="off" value={typed[breed]} onChange={(event) => setTyped({ ...typed, [breed]: event.target.value })} error={wrong(breed) && t.priceError(format.number(leastPrice))} />
        ))}
      </div>
      <FormError>{error ? errorText(error) : null}</FormError>
      <Button type="submit" disabled={busy || !changed.length} className="justify-self-start">
        {s.save}
      </Button>
    </form>
  );
}
