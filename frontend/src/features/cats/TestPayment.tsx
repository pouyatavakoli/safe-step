"use client";

import { BackButton } from "@/components/BackButton";
import { useRouter } from "next/navigation";
import { useState } from "react";
import { Button, ButtonLink } from "@/components/Button";
import { EmptyState } from "@/components/EmptyState";
import { FormError } from "@/components/FormError";
import { shared } from "@/components/messages";
import { Loading, LoadError } from "@/components/Status";
import { useErrorText } from "@/components/useErrorText";
import { api } from "@/lib/api";
import { useFormat, useMessages } from "@/lib/i18n/client";
import type { Donation } from "@/lib/types";
import { useApi } from "@/lib/useApi";
import { catMessages } from "./messages";

/** Stands in for the payment provider while the site uses the sample API. */
export function TestPayment({ id }: { id: string }) {
  const t = useMessages(catMessages);
  const s = useMessages(shared);
  const format = useFormat();
  const router = useRouter();
  const errorText = useErrorText();
  const [busy, setBusy] = useState(false);
  const [problem, setProblem] = useState<unknown>(null);
  const { data: donation, error, reload } = useApi<Donation>(`/donations/${id}`);

  async function finish(result: "paid" | "cancelled" | "failed") {
    setBusy(true);
    setProblem(null);
    try {
      await api.post(`/sample/payments/${id}`, { result });
      router.replace(`/cats/result/${id}`);
    } catch (failure) {
      setProblem(failure);
      setBusy(false);
    }
  }

  return (
    <main id="main" className="page max-w-[520px]">
      <BackButton to="/cats" />
      <h1 className="text-3xl">{t.test}</h1>
      <p className="mt-2 rounded-lg bg-warn-soft px-4 py-3 text-warn">{t.testLead}</p>
      {error ? (
        <LoadError error={error} retry={reload} />
      ) : !donation ? (
        <Loading />
      ) : donation.status !== "pending" && !busy ? (
        <EmptyState title={t.testDone}>
          <ButtonLink href={`/cats/result/${id}`}>{s.next}</ButtonLink>
        </EmptyState>
      ) : (
        <div className="card mt-5 grid gap-3">
          <p>{donation.cat ? t.catStay(donation.cat.name, format.number(donation.days!)) : t.gift}</p>
          <p className="font-display text-4xl">{t.toman(format.number(donation.amount))}</p>
          <FormError>{problem ? errorText(problem) : null}</FormError>
          <Button disabled={busy} onClick={() => void finish("paid")}>
            {t.payTest}
          </Button>
          <Button variant="plain" disabled={busy} onClick={() => void finish("cancelled")}>
            {t.cancelTest}
          </Button>
          <Button variant="plain" disabled={busy} onClick={() => void finish("failed")}>
            {t.failTest}
          </Button>
        </div>
      )}
    </main>
  );
}
