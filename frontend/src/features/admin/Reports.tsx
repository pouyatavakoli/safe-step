"use client";

import Link from "next/link";
import { useState, type ReactNode } from "react";
import { Button } from "@/components/Button";
import { ConfirmDialog } from "@/components/ConfirmDialog";
import { EmptyState } from "@/components/EmptyState";
import { FormError } from "@/components/FormError";
import { around, Steps } from "@/components/Steps";
import { Loading, LoadError } from "@/components/Status";
import { useToast } from "@/components/Toast";
import { useErrorText } from "@/components/useErrorText";
import { contentMessages } from "@/features/content/messages";
import { placePath } from "@/features/cities/cities";
import { useFullPlaceName } from "@/features/map/usePlaceName";
import { useSafety } from "@/features/safety/useSafety";
import { api } from "@/lib/api";
import { useFormat, useLocale, useMessages } from "@/lib/i18n/client";
import type { Content, Report } from "@/lib/types";
import { useApi } from "@/lib/useApi";
import { useSubmit } from "@/lib/useSubmit";
import { AdminPage } from "./AdminShell";
import { moderationMessages } from "./moderationMessages";

export function Reports() {
  const t = useMessages(moderationMessages);
  const c = useMessages(contentMessages);
  const format = useFormat();
  const titleOf = useContentTitle();
  const { data: reports, error, reload } = useApi<Report[]>("/admin/reports");
  const [chosen, setChosen] = useState<number | null>(null);
  const report = reports?.find((item) => item.id === chosen) ?? reports?.[0];
  const sides = reports && report && around(reports, reports.indexOf(report));
  const step = (to: Report) => ({ name: titleOf(to.content), go: () => setChosen(to.id) });

  return (
    <AdminPage title={t.reports} needs="reports.review">
      {error ? (
        <LoadError error={error} retry={reload} />
      ) : !reports ? (
        <Loading />
      ) : !report ? (
        <div className="card">
          <EmptyState title={t.allHandled} />
        </div>
      ) : (
        <div className="grid items-start gap-5 lg:grid-cols-[320px_minmax(0,1fr)]">
          <ul aria-label={t.reportList} className="grid gap-2">
            {reports.map((item) => (
              <li key={item.id}>
                <button
                  type="button"
                  aria-pressed={item === report}
                  onClick={() => setChosen(item.id)}
                  className="w-full rounded-xl border border-line bg-paper px-4 py-3 text-start hover:border-teal aria-pressed:border-teal aria-pressed:bg-teal/10"
                >
                  <span className="flex items-baseline justify-between gap-3">
                    <strong>{c.reasons[item.reason] ?? item.reason}</strong>
                    <span className="shrink-0 text-sm text-muted">{format.date(item.created_at)}</span>
                  </span>
                  <span className="line-clamp-1 text-[15px] text-muted">{titleOf(item.content)}</span>
                </button>
              </li>
            ))}
          </ul>
          <div className="card">
            {sides && <Steps previous={step(sides[0])} next={step(sides[1])} className="float-end -m-2" />}
            <ReportDetails key={report.id} report={report} onDone={reload} />
          </div>
        </div>
      )}
    </AdminPage>
  );
}

function useContentTitle() {
  const t = useMessages(moderationMessages);
  const { describe } = useSafety();
  const list = new Intl.ListFormat(useLocale(), { type: "unit", style: "short" });
  return (content: Content) => content.title || list.format(describe(content.option_ids)) || content.body || t.gone;
}

function ReportDetails({ report, onDone }: { report: Report; onDone: () => void }) {
  const t = useMessages(moderationMessages);
  const c = useMessages(contentMessages);
  const nameOf = useFullPlaceName();
  const titleOf = useContentTitle();
  const toast = useToast();
  const errorText = useErrorText();
  const [removing, setRemoving] = useState(false);
  const { content } = report;
  const visible = content.status === "visible";

  async function resolve(upheld: boolean) {
    await api.post(`/admin/reports/${report.id}/resolve`, { upheld });
    toast(upheld ? t.removed : t.dismissed);
    onDone();
  }
  const { busy, error, submit: dismiss } = useSubmit(() => resolve(false));

  const facts: [label: string, value: ReactNode][] = [
    [t.writtenBy, content.author ? <Person {...content.author} /> : t.nobody],
    [
      t.place,
      <Link key="place" href={placePath(content)} className="link">
        {nameOf(content)}
      </Link>,
    ],
    [t.reportedBy, report.reporter ? <Person key="reporter" {...report.reporter} /> : c.formerMember],
    ...(report.details ? ([[t.note, <span key="note" dir="auto">{report.details}</span>]] as [string, ReactNode][]) : []),
  ];

  return (
    <section aria-label={c.reasons[report.reason] ?? report.reason} className="grid gap-5 [overflow-wrap:anywhere]">
      <h2 className="text-xl">{c.reasons[report.reason] ?? report.reason}</h2>
      <blockquote className="rounded-lg border-s-4 border-teal bg-wash px-4 py-3">
        <h3 dir="auto">{titleOf(content)}</h3>
        {(content.title || content.option_ids.length > 0) && content.body && (
          <p dir="auto" className="whitespace-pre-line text-muted">
            {content.body}
          </p>
        )}
        {content.url && (
          <a href={content.url} target="_blank" rel="noreferrer nofollow" dir="ltr" className="link">
            {content.url}
          </a>
        )}
      </blockquote>
      <dl className="grid gap-x-6 gap-y-2 sm:grid-cols-[max-content_1fr]">
        {facts.map(([label, value]) => (
          <div key={label} className="contents">
            <dt className="text-muted">{label}</dt>
            <dd>{value}</dd>
          </div>
        ))}
      </dl>
      {Boolean(error) && <FormError>{errorText(error)}</FormError>}
      <div className="flex flex-wrap gap-2">
        {visible && <Button onClick={() => setRemoving(true)}>{t.removePost}</Button>}
        <Button variant="plain" disabled={busy} onClick={() => dismiss()}>
          {t.dismiss}
        </Button>
      </div>
      {removing && (
        <ConfirmDialog title={t.removeTitle} action={t.removePost} onClose={() => setRemoving(false)} onConfirm={() => resolve(true)}>
          {t.removeLead}
        </ConfirmDialog>
      )}
    </section>
  );
}

function Person({ id, display_name }: { id: number; display_name: string }) {
  return (
    <Link href={`/users/${id}`} className="link">
      <bdi>{display_name}</bdi>
    </Link>
  );
}
