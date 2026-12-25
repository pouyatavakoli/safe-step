"use client";

import Link from "next/link";
import { useState } from "react";
import { Badge } from "@/components/Badge";
import { Button } from "@/components/Button";
import { EmptyState } from "@/components/EmptyState";
import { TextField } from "@/components/Field";
import { FormError } from "@/components/FormError";
import { shared } from "@/components/messages";
import { Pager } from "@/components/Pager";
import { StatList } from "@/components/Stats";
import { SearchField } from "@/components/SearchField";
import { Loading, LoadError } from "@/components/Status";
import { Table } from "@/components/Table";
import { Tabs } from "@/components/Tabs";
import { useToast } from "@/components/Toast";
import { useErrorText } from "@/components/useErrorText";
import { careMessages } from "@/features/cats/careMessages";
import { donationMessages } from "@/features/cats/donationMessages";
import { CatPicture } from "@/features/cats/CatArt";
import { catMessages } from "@/features/cats/messages";
import { daysUntil } from "@/features/cats/rules";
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
import { CatActionDialog, type CatAction } from "./catDialogs";
import { DonationsList } from "./DonationsList";

const pageSize = 20;
const leastPrice = 1000;

export function CatsAdmin() {
  const t = useMessages(careMessages);
  const d = useMessages(donationMessages);
  const [tab, setTab] = useFilter<"cats" | "donations" | "prices">("tab", "cats");
  const allowed = can(useSession(), "donations.manage");
  return (
    <AdminPage title={t.admin} needs="donations.manage">
      {allowed && (
        <div className="grid grid-cols-[minmax(0,1fr)] gap-7">
          <Money />
          <div>
            <Tabs label={t.admin} tabs={{ cats: d.cats, donations: d.donations, prices: d.prices }} value={tab} onChange={setTab} className="mb-5">
              {tab === "donations" ? <DonationsList /> : tab === "prices" ? <Prices /> : <AllCats />}
            </Tabs>
          </div>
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
  const d = useMessages(donationMessages);
  const [query, setQuery] = useFilter("q", "");
  const search = useDelayed(query.trim());
  const [page, setPage] = useState(0);
  const [open, setOpen] = useState<{ cat: AdminCat; what: CatAction } | null>(null);
  const { data, error, reload } = useApi<Page<AdminCat>>(`/admin/cats?query=${encodeURIComponent(search)}&limit=${pageSize}&offset=${page * pageSize}`);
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
                {cat.donation_id ? (
                  <Link href={`/admin/cats/donations/${cat.donation_id}`} className="link">
                    <bdi>{cat.name}</bdi>
                  </Link>
                ) : (
                  <bdi>{cat.name}</bdi>
                )}
              </span>
            </th>
            <td data-label={t.place}>{nameOf(cat)}</td>
            <td data-label={t.person}>
              <bdi>{cat.owner?.display_name ?? "–"}</bdi>
              {cat.anonymous && <span className="block text-sm text-muted">{t.asksUnnamed}</span>}
            </td>
            <td data-label={t.paid}>{format.number(cat.paid)}</td>
            <td data-label={t.lastDay}>{format.date(cat.ends_at!)}</td>
            <td data-label={t.status}>
              {cat.hidden_reason !== null ? <Badge tone="bad">{t.hidden}</Badge> : daysUntil(cat.ends_at!) ? <Badge tone="ok">{t.shown}</Badge> : <Badge>{t.gone}</Badge>}
            </td>
            <td className="actions">
              <span className="flex justify-end gap-2">
                {daysUntil(cat.ends_at!) > 0 && (
                  <Button size="sm" variant="plain" aria-label={d.changeOf(cat.name)} onClick={() => setOpen({ cat, what: "change" })}>
                    {d.change}
                  </Button>
                )}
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
      {open && <CatActionDialog cat={open.cat} what={open.what} onClose={() => setOpen(null)} onDone={reload} />}
    </section>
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
