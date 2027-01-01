"use client";

import Link from "next/link";
import { useEffect, useRef, useState, type ReactNode, type Ref } from "react";
import { Avatar } from "@/components/Avatar";
import { Badge } from "@/components/Badge";
import { Button } from "@/components/Button";
import { ConfirmDialog } from "@/components/ConfirmDialog";
import { EmptyState } from "@/components/EmptyState";
import { Select } from "@/components/Field";
import { FormError } from "@/components/FormError";
import { Pager } from "@/components/Pager";
import { SearchField } from "@/components/SearchField";
import { Loading, LoadError } from "@/components/Status";
import { around, Steps } from "@/components/Steps";
import { Tabs } from "@/components/Tabs";
import { useToast } from "@/components/Toast";
import { useErrorText } from "@/components/useErrorText";
import { CatPicture } from "@/features/cats/CatArt";
import { contentMessages } from "@/features/content/messages";
import { placePath } from "@/features/cities/cities";
import { useFullPlaceName } from "@/features/map/usePlaceName";
import { AspectChips } from "@/features/reviews/AspectChips";
import { can } from "@/lib/access";
import { api } from "@/lib/api";
import { useFormat, useMessages } from "@/lib/i18n/client";
import { useSession } from "@/lib/session";
import type { Content, Report, ReportKind } from "@/lib/types";
import { useDelayed } from "@/lib/useDelayed";
import { useFilter } from "@/lib/useFilter";
import { usePage } from "@/lib/usePage";
import { useSubmit } from "@/lib/useSubmit";
import { AdminPage } from "./AdminShell";
import { moderationMessages } from "./moderationMessages";
import { SmallImages } from "./SmallImages";
import { useReviewName } from "./useReviewName";
import { BanDialog } from "./Users";

export function Reports() {
  const t = useMessages(moderationMessages);
  const [status, setStatus] = useFilter<"open" | "decided">("status", "open");
  const allowed = can(useSession(), "reports.review");
  return (
    <AdminPage title={t.reports} needs="reports.review">
      {allowed && (
        <Tabs label={t.reports} tabs={{ open: t.openTab, decided: t.decidedTab }} value={status} onChange={setStatus} className="mb-5">
          <ReportList status={status} />
        </Tabs>
      )}
    </AdminPage>
  );
}

function ReportList({ status }: { status: "open" | "decided" }) {
  const t = useMessages(moderationMessages);
  const c = useMessages(contentMessages);
  const format = useFormat();
  const nameOf = useReportedName();
  const [query, setQuery] = useFilter("q", "");
  const [kind, setKind] = useFilter<ReportKind | "">("kind", "");
  const search = useDelayed(query.trim());
  const { items: reports, error, reload, total, page, pages, setPage, turning } = usePage<Report>(`/admin/reports?status=${status}&kind=${kind}&query=${encodeURIComponent(search)}`);
  const [chosen, setChosen] = useState<number | null>(null);
  const report = reports?.find((item) => item.id === chosen) ?? reports?.[0];
  const sides = reports && report && around(reports, reports.indexOf(report));
  const step = (to: Report) => ({ name: nameOf(to), go: () => setChosen(to.id) });
  // After a decision the button that was pressed is gone, so the focus goes to what is on the screen next.
  const decided = useRef(false);
  const details = useRef<HTMLHeadingElement>(null);
  const nothing = useRef<HTMLDivElement>(null);
  useEffect(() => {
    if (!reports || !decided.current) return;
    decided.current = false;
    (details.current ?? nothing.current)?.focus();
  }, [reports]);

  function done(report: Report, upheld: boolean) {
    decided.current = true;
    if (status === "open" && reports) {
      const at = reports.indexOf(report);
      // Upholding one closes all other open reports about the same thing.
      const closes = (other: Report) => upheld && other.kind === report.kind && aboutId(other) === aboutId(report);
      const next = [...reports.slice(at + 1), ...reports.slice(0, at).reverse()].find((other) => !closes(other));
      setChosen(next?.id ?? null);
    }
    reload();
  }
  const empty = search || kind ? t.noMatch : status === "open" ? t.allHandled : t.noDecided;

  return (
    <>
      <div className="mb-4 flex flex-wrap gap-2.5">
        <SearchField label={t.searchReports} value={query} onChange={setQuery} className="w-full sm:max-w-80" />
        <Select aria-label={t.kindLabel} value={kind} onChange={(event) => setKind(event.target.value as ReportKind | "")} className="max-sm:flex-1">
          <option value="">{t.everyKind}</option>
          {Object.entries(t.kinds).map(([key, label]) => (
            <option key={key} value={key}>
              {label}
            </option>
          ))}
        </Select>
      </div>
      {error ? (
        <LoadError error={error} retry={reload} />
      ) : !reports ? (
        <Loading />
      ) : !report ? (
        <div ref={nothing} tabIndex={-1} className="card">
          <EmptyState title={empty} />
        </div>
      ) : (
        <div className="grid items-start gap-5 lg:grid-cols-[320px_minmax(0,1fr)]">
          <div>
            <ul aria-label={status === "open" ? t.reportList : t.decidedTab} aria-busy={turning} className={`grid gap-2 max-lg:max-h-72 max-lg:overflow-auto ${turning ? "opacity-60" : ""}`}>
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
                    <span className="line-clamp-1 text-[15px] text-muted">{nameOf(item)}</span>
                    {item.open_reports > 1 && (
                      <span className="mt-1.5 block">
                        <Badge tone="warn">{t.reportsOfIt(item.open_reports, format.number(item.open_reports))}</Badge>
                      </span>
                    )}
                  </button>
                </li>
              ))}
            </ul>
            <Pager
              page={page}
              pages={pages}
              onPage={(next) => {
                setChosen(null);
                setPage(next);
              }}
              total={t.totalReports(total, format.number(total))}
            />
          </div>
          <ReportDetails key={report.id} heading={details} report={report} onDone={(upheld) => done(report, upheld)} steps={sides && <Steps previous={step(sides[0])} next={step(sides[1])} className="-m-2" />} />
        </div>
      )}
    </>
  );
}

const aboutId = ({ content, cat, user }: Report) => (content ?? cat ?? user)?.id;

/** What a report is about, in a few words. */
function useReportedName() {
  const t = useMessages(moderationMessages);
  const titleOf = useReviewName();
  return ({ content, cat, user }: Report) => (content ? titleOf(content) : (cat?.name ?? user?.display_name ?? t.gone));
}

type DetailsProps = { report: Report; heading: Ref<HTMLHeadingElement>; onDone: (upheld: boolean) => void; steps: ReactNode };

function ReportDetails({ report, heading, onDone, steps }: DetailsProps) {
  const t = useMessages(moderationMessages);
  const c = useMessages(contentMessages);
  const format = useFormat();
  const nameOf = useFullPlaceName();
  const toast = useToast();
  const errorText = useErrorText();
  const me = useSession();
  const mayBan = can(me, "users.ban");
  const [asking, setAsking] = useState<"act" | "undo" | "ban" | null>(null);
  const { kind, content, cat, user, status } = report;
  const place = content ?? cat;
  const writer = content ? content.author : cat?.owner;
  const isReply = content?.kind === "comment";
  const act = { post: isReply ? [t.removeReply, t.removeReplyTitle, t.removeLead] : [t.removePost, t.removeTitle, t.removeLead], cat: [t.hideCat, t.hideCatTitle, t.hideCatLead], user: [t.banPerson, t.banPersonTitle, t.banPersonLead] }[kind] as [string, string, string];
  // Somebody may have dealt with the thing itself in the meantime, or its writer deleted it.
  const canAct = kind === "post" ? content?.status !== "deleted" : kind === "cat" || mayBan;

  async function resolve(upheld: boolean) {
    await api.post(`/admin/reports/${report.id}/resolve`, { upheld });
    toast(status !== "open" ? t.undone : !upheld ? t.dismissed : kind === "post" ? (isReply ? t.removedReply : t.removed) : `${t.upheld[kind]}.`);
    onDone(upheld);
  }
  const { busy, error, submit: dismiss } = useSubmit(() => resolve(false));

  const facts: [label: string, value: ReactNode][] = [];
  if (kind !== "user") facts.push([t.writtenBy, writer ? <Person {...writer} /> : content?.anonymous ? t.unnamed : t.nobody]);
  if (place)
    facts.push([
      t.place,
      <Link key="place" href={placePath(place)} className="link">
        {nameOf(place)}
      </Link>,
    ]);
  if (content) {
    facts.push([t.written, format.date(content.created_at)]);
    facts.push([t.votes, format.number(content.score)]);
  }
  facts.push([t.reportedBy, report.reporter ? <Person key="reporter" {...report.reporter} /> : c.formerMember]);
  if (report.details) facts.push([t.note, <span key="note" dir="auto">{report.details}</span>]);

  return (
    <section aria-label={c.reasons[report.reason] ?? report.reason} className="card grid gap-5 [overflow-wrap:anywhere]">
      <header className="flex items-start justify-between gap-4">
        <div>
          <h2 ref={heading} tabIndex={-1} className="text-xl">{c.reasons[report.reason] ?? report.reason}</h2>
          {report.open_reports > 1 && (
            <p className="mt-1">
              <Badge tone="warn">{t.reportsOfIt(report.open_reports, format.number(report.open_reports))}</Badge>
            </p>
          )}
          {status !== "open" && (
            <p className="mt-1 flex flex-wrap items-center gap-2 text-[15px] text-muted">
              <Badge tone={status === "upheld" ? "bad" : "plain"}>{status === "upheld" ? t.upheld[kind] : t.left}</Badge>
              {report.decided_by && t.decidedBy(report.decided_by, format.date(report.decided_at!))}
            </p>
          )}
        </div>
        {steps}
      </header>
      {content && <WholeReview content={content} />}
      {cat && (
        <div className="flex items-center gap-4 rounded-lg bg-wash p-3">
          <CatPicture breed={cat.breed} activity={cat.activity} className="h-20 w-24" />
          <strong className="text-lg">
            <bdi>{cat.name}</bdi>
          </strong>
        </div>
      )}
      {user && (
        <Link href={`/users/${user.id}`} className="flex items-center gap-4 rounded-lg bg-wash p-3 hover:bg-line">
          <Avatar name={user.display_name} />
          <span>
            <strong className="block text-lg">
              <bdi>{user.display_name}</bdi>
            </strong>
            {user.bio && (
              <span dir="auto" className="block text-muted">
                {user.bio}
              </span>
            )}
          </span>
        </Link>
      )}
      <dl className="grid gap-x-6 gap-y-2 sm:grid-cols-[max-content_1fr]">
        {facts.map(([label, value]) => (
          <div key={label} className="contents">
            <dt className="text-muted">{label}</dt>
            <dd>{value}</dd>
          </div>
        ))}
      </dl>
      {Boolean(error) && <FormError>{errorText(error)}</FormError>}
      {kind === "user" && !mayBan && <p className="text-[15px] text-muted">{t.needsBan}</p>}
      <div className="flex flex-wrap gap-2">
        {status !== "upheld" && canAct && (
          <Button variant={status === "open" ? "primary" : "plain"} onClick={() => setAsking("act")}>
            {act[0]}
          </Button>
        )}
        {status === "open" && (
          <Button variant="plain" disabled={busy} onClick={() => dismiss()}>
            {t.dismiss}
          </Button>
        )}
        {status === "upheld" && canAct && (
          <Button variant="plain" onClick={() => setAsking("undo")}>
            {t.decideAgain}
          </Button>
        )}
        {content?.author && mayBan && content.author.id !== me?.id && (
          <Button variant="plain" onClick={() => setAsking("ban")}>
            {t.banWriter}
          </Button>
        )}
      </div>
      {asking === "act" && (
        <ConfirmDialog title={act[1]} action={act[0]} onClose={() => setAsking(null)} onConfirm={() => resolve(true)}>
          {act[2]}
        </ConfirmDialog>
      )}
      {asking === "ban" && content?.author && <BanDialog user={content.author} onClose={() => setAsking(null)} onDone={() => {}} />}
      {asking === "undo" && (
        <ConfirmDialog title={t.undoTitle} action={t.undoAction[kind]} onClose={() => setAsking(null)} onConfirm={() => resolve(false)}>
          {t.undoLead[kind]}
        </ConfirmDialog>
      )}
    </section>
  );
}

/** Everything that visitors can see of a review. */
function WholeReview({ content }: { content: Content }) {
  const t = useMessages(moderationMessages);
  const { title, body, aspects, images } = content;
  return (
    <blockquote className="grid gap-2.5 rounded-lg border-s-4 border-teal bg-wash px-4 py-3">
      {title && <h3 dir="auto">{title}</h3>}
      {aspects.length > 0 && (
        <div className="[&_li]:bg-paper">
          <AspectChips aspects={aspects} />
        </div>
      )}
      {body && (
        <p dir="auto" className="whitespace-pre-line">
          {body}
        </p>
      )}
      <SmallImages images={images} />
      {!title && !body && !aspects.length && !images.length && <p className="text-muted">{t.gone}</p>}
    </blockquote>
  );
}

function Person({ id, display_name }: { id: number; display_name: string }) {
  return (
    <Link href={`/users/${id}`} className="link">
      <bdi>{display_name}</bdi>
    </Link>
  );
}
