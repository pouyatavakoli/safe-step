"use client";

import Link from "next/link";
import { useId } from "react";
import { Button } from "@/components/Button";
import { shared } from "@/components/messages";
import { Loading, LoadError } from "@/components/Status";
import { useToast } from "@/components/Toast";
import { useErrorText } from "@/components/useErrorText";
import { useFormat, useMessages } from "@/lib/i18n/client";
import type { Donation } from "@/lib/types";
import { usePages } from "@/lib/usePages";
import { DonationStatus } from "./DonationStatus";
import { donationMessages } from "./donationMessages";
import { catMessages } from "./messages";
import { useContinuePay, usePayUrl } from "./usePay";

/** What a person gave, under their cats. Nothing shows for people who never gave. */
export function MyDonations() {
  const t = useMessages(donationMessages);
  const s = useMessages(shared);
  const toast = useToast();
  const errorText = useErrorText();
  const { items, error, reload, hasMore, loadMore, loadingMore } = usePages<Donation>("/me/donations?");
  if (error) {
    return (
      <section className="mt-8">
        <h2 className="text-lg">{t.mine}</h2>
        <LoadError error={error} retry={reload} />
      </section>
    );
  }
  if (!items) return <Loading />;
  if (!items.length) return null;
  return (
    <section className="mt-8">
      <h2 className="text-lg">{t.mine}</h2>
      <p className="text-muted">{t.mineLead}</p>
      <ul className="mt-2 divide-y divide-line">
        {items.map((donation) => (
          <DonationRow key={donation.id} donation={donation} />
        ))}
      </ul>
      {hasMore && (
        <Button variant="plain" className="mt-2" disabled={loadingMore} onClick={() => loadMore().catch((problem) => toast(errorText(problem)))}>
          {s.more}
        </Button>
      )}
    </section>
  );
}

function DonationRow({ donation }: { donation: Donation }) {
  const t = useMessages(donationMessages);
  const c = useMessages(catMessages);
  const format = useFormat();
  const id = useId();
  const payUrl = usePayUrl(donation);
  const continuePay = useContinuePay();
  const amount = c.toman(format.number(donation.amount));
  const kind = t.kinds[donation.kind];
  return (
    <li className="flex flex-wrap items-center gap-x-4 gap-y-1 py-3">
      <div className="min-w-0 flex-1">
        <Link id={id} href={`/cats/result/${donation.id}`} aria-label={t.nameOf([amount, kind, ...(donation.cat ? [donation.cat.name] : [])])} className="link inline-flex min-h-11 items-center font-bold">
          {amount}
        </Link>
        <span className="block text-sm text-muted [overflow-wrap:anywhere]">
          {kind}
          {donation.cat && (
            <>
              {" · "}
              <bdi>{donation.cat.name}</bdi>
            </>
          )}
          {" · "}
          {format.date(donation.created_at)}
        </span>
        {donation.deleted_reason && (
          <span dir="auto" className="block text-sm">
            {t.deletedWhy(donation.deleted_reason)}
          </span>
        )}
      </div>
      <DonationStatus status={donation.deleted_reason ? "deleted" : donation.status} />
      {payUrl && (
        <Button size="sm" aria-describedby={id} onClick={() => continuePay(payUrl)}>
          {c.pay}
        </Button>
      )}
    </li>
  );
}
