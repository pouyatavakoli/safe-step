"use client";

import Link from "next/link";
import { useState } from "react";
import { EmptyState } from "@/components/EmptyState";
import { inputClass } from "@/components/Field";
import { Pager } from "@/components/Pager";
import { Marked, SearchField } from "@/components/SearchField";
import { Loading, LoadError } from "@/components/Status";
import { Table } from "@/components/Table";
import { DonationStatus } from "@/features/cats/DonationStatus";
import { donationMessages } from "@/features/cats/donationMessages";
import { useFormat, useMessages } from "@/lib/i18n/client";
import type { AdminDonation, Page } from "@/lib/types";
import { useApi } from "@/lib/useApi";
import { useDelayed } from "@/lib/useDelayed";
import { useFilter } from "@/lib/useFilter";

const pageSize = 20;
/** Every payment that somebody started, with or without a cat. Each has its own page. */
export function DonationsList() {
  const t = useMessages(donationMessages);
  const format = useFormat();
  const [query, setQuery] = useFilter("q", "");
  const [status, setStatus] = useFilter("status", "");
  const [page, setPage] = useState(0);
  const search = useDelayed(query.trim());
  const { data, error, reload } = useApi<Page<AdminDonation>>(`/admin/donations?${new URLSearchParams({ query: search, status, limit: String(pageSize), offset: String(page * pageSize) })}`);
  const filter = (set: (value: string) => void) => (value: string) => {
    set(value);
    setPage(0);
  };
  return (
    <section aria-label={t.donations}>
      <div className="mb-4 flex flex-wrap gap-2.5">
        <SearchField label={t.search} value={query} onChange={filter(setQuery)} className="w-full sm:max-w-96" />
        <select aria-label={t.status} value={status} onChange={(event) => filter(setStatus)(event.target.value)} className={`${inputClass} !w-auto max-sm:flex-1`}>
          <option value="">{t.everyStatus}</option>
          {Object.entries(t.statuses).map(([key, label]) => (
            <option key={key} value={key}>
              {label}
            </option>
          ))}
        </select>
      </div>
      {error ? (
        <LoadError error={error} retry={reload} />
      ) : !data ? (
        <Loading />
      ) : !data.items.length ? (
        <div className="card">
          <EmptyState title={search || status ? t.noMatch : t.none} />
        </div>
      ) : (
        <>
          <Table
            label={t.donations}
            head={[t.number, t.person, t.kind, t.amount, t.date, t.status].map((label) => (
              <th key={label} scope="col">
                {label}
              </th>
            ))}
          >
            {data.items.map((donation) => (
              <tr key={donation.id}>
                <th scope="row">
                  <Link href={`/admin/cats/donations/${donation.id}`} aria-label={t.donation(String(donation.id))} className="link inline-flex min-h-9 items-center">
                    <bdi>{donation.id}</bdi>
                  </Link>
                </th>
                <td data-label={t.person}>
                  <bdi>
                    <Marked text={donation.person?.display_name ?? t.formerMember} query={query} />
                  </bdi>
                  {donation.anonymous && <span className="block text-sm text-muted">{t.unnamed}</span>}
                </td>
                <td data-label={t.kind}>
                  {t.kinds[donation.kind]}
                  {donation.cat && (
                    <bdi className="block text-sm text-muted">
                      <Marked text={donation.cat.name} query={query} />
                    </bdi>
                  )}
                </td>
                <td data-label={t.amount}>{format.number(donation.amount)}</td>
                <td data-label={t.date}>{format.date(donation.created_at)}</td>
                <td data-label={t.status}>
                  <DonationStatus status={donation.deleted ? "deleted" : donation.status} />
                </td>
              </tr>
            ))}
          </Table>
          <Pager page={page} pages={Math.max(1, Math.ceil(data.total / pageSize))} onPage={setPage} total={t.count(data.total, format.number(data.total))} />
        </>
      )}
    </section>
  );
}
