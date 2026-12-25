"use client";

import { Button } from "@/components/Button";
import { shared } from "@/components/messages";
import { useToast } from "@/components/Toast";
import { useErrorText } from "@/components/useErrorText";
import { useFormat, useMessages } from "@/lib/i18n/client";
import type { MyDonation } from "@/lib/types";
import { usePages } from "@/lib/usePages";
import { DonationStatus } from "./DonationStatus";
import { donationMessages } from "./donationMessages";
import { catMessages } from "./messages";

/** What a person gave, under their cats. Nothing shows for people who never gave. */
export function MyDonations() {
  const t = useMessages(donationMessages);
  const c = useMessages(catMessages);
  const s = useMessages(shared);
  const format = useFormat();
  const toast = useToast();
  const errorText = useErrorText();
  const { items, hasMore, loadMore, loadingMore } = usePages<MyDonation>("/me/donations?");
  if (!items?.length) return null;
  return (
    <section className="mt-8">
      <h2 className="text-lg">{t.mine}</h2>
      <p className="text-muted">{t.mineLead}</p>
      <ul className="mt-2 divide-y divide-line">
        {items.map((donation) => (
          <li key={donation.id} className="flex flex-wrap items-center gap-x-4 gap-y-1 py-3">
            <div className="min-w-0 flex-1">
              <strong className="block">{c.toman(format.number(donation.amount))}</strong>
              <span className="block text-sm text-muted [overflow-wrap:anywhere]">
                {t.kinds[donation.kind]}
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
          </li>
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
