"use client";

import Link from "next/link";
import { useState, type ReactNode } from "react";
import { BackButton } from "@/components/BackButton";
import { Badge } from "@/components/Badge";
import { Button, ButtonLink } from "@/components/Button";
import { Loading, LoadError } from "@/components/Status";
import { useToast } from "@/components/Toast";
import { careMessages } from "@/features/cats/careMessages";
import { DonationStatus } from "@/features/cats/DonationStatus";
import { donationMessages } from "@/features/cats/donationMessages";
import { CatPicture } from "@/features/cats/CatArt";
import { catMessages } from "@/features/cats/messages";
import { daysUntil } from "@/features/cats/rules";
import { contentMessages } from "@/features/content/messages";
import { placePath } from "@/features/cities/cities";
import { useFullPlaceName } from "@/features/map/usePlaceName";
import { can } from "@/lib/access";
import { api } from "@/lib/api";
import { useFormat, useMessages } from "@/lib/i18n/client";
import { useSession } from "@/lib/session";
import type { AdminDonationDetail } from "@/lib/types";
import { useApi } from "@/lib/useApi";
import { AdminPage } from "./AdminShell";
import { CatActionDialog, ReasonDialog, type CatAction } from "./catDialogs";

/** One donation: who gave, what for, and everything that happened to it. */
export function DonationAdmin({ id }: { id: string }) {
  const t = useMessages(donationMessages);
  const format = useFormat();
  const allowed = can(useSession(), "donations.manage");
  return (
    <AdminPage title={t.donation(format.id(id))} needs="donations.manage">
      <BackButton to="/admin/cats?tab=donations" />
      {allowed && <Details id={id} />}
    </AdminPage>
  );
}

function Details({ id }: { id: string }) {
  const t = useMessages(donationMessages);
  const format = useFormat();
  const { data, error, reload, setData } = useApi<AdminDonationDetail>(`/admin/donations/${encodeURIComponent(id)}`);
  const [removing, setRemoving] = useState(false);
  const toast = useToast();
  if (error) return <LoadError error={error} retry={reload} />;
  if (!data) return <Loading />;
  const facts: [label: string, value: ReactNode][] = [
    [
      t.person,
      <span key="person">
        {data.person ? (
          <Link href={`/users/${data.person.id}`} className="link">
            <bdi>{data.person.display_name}</bdi>
          </Link>
        ) : (
          t.formerMember
        )}
        {data.anonymous && <span className="block text-sm text-muted">{t.unnamed}</span>}
      </span>,
    ],
    [t.kind, t.kinds[data.kind]],
    [t.amount, format.number(data.amount)],
    ...(data.days ? [[t.days, format.number(data.days)] as [string, string]] : []),
    [t.date, format.date(data.created_at)],
  ];
  return (
    <div className="grid items-start gap-5 lg:grid-cols-2">
      <section className="card">
        <h2 className="mb-3 flex items-center gap-3 text-lg">
          {t.payment} <DonationStatus status={data.status} />
          {data.deleted && <DonationStatus status="deleted" />}
        </h2>
        <Facts facts={facts} />
        {!data.deleted && (
          <Button variant="danger" className="mt-5" onClick={() => setRemoving(true)}>
            {t.remove}
          </Button>
        )}
      </section>
      <CatOfDonation donation={data} onChange={reload} />
      <Story events={data.events} />
      {removing && (
        <ReasonDialog
          title={t.removeTitle(format.id(id))}
          action={t.remove}
          onClose={() => setRemoving(false)}
          onConfirm={async (reason) => {
            setData(await api.post<AdminDonationDetail>(`/admin/donations/${data.id}/delete`, { reason }));
            toast(t.removed);
          }}
        >
          {data.status === "paid" && <p>{data.kind === "gift" || !data.cat ? t.removeGift : data.kind === "cat" ? t.removeCat(data.cat.name) : t.removeDays(data.cat.name)}</p>}
          <p>{t.recordStays}</p>
          {data.status === "paid" && <p>{t.refund}</p>}
        </ReasonDialog>
      )}
    </div>
  );
}

function CatOfDonation({ donation, onChange }: { donation: AdminDonationDetail; onChange: () => void }) {
  const t = useMessages(donationMessages);
  const care = useMessages(careMessages);
  const c = useMessages(catMessages);
  const post = useMessages(contentMessages);
  const format = useFormat();
  const nameOf = useFullPlaceName();
  const [open, setOpen] = useState<CatAction | null>(null);
  const { cat } = donation;
  const live = Boolean(cat?.ends_at && daysUntil(cat.ends_at));
  return (
    <section className="card">
      <h2 className="mb-3 text-lg">{t.cat}</h2>
      {!cat ? (
        <p className="text-muted">{t.noCat}</p>
      ) : (
        <>
          <div className="mb-3 flex items-center gap-4">
            <CatPicture breed={cat.breed} activity={live ? cat.activity : "sleep"} className={`h-20 w-24 rounded-lg bg-wash p-1 ${live ? "" : "opacity-60"}`} />
            <div className="min-w-0">
              <strong className="block truncate text-lg">
                <bdi>{cat.name}</bdi>
              </strong>
              {cat.hidden_reason !== null ? <Badge tone="bad">{care.hidden}</Badge> : live ? <Badge tone="ok">{care.shown}</Badge> : <Badge>{t.gone}</Badge>}
            </div>
          </div>
          <Facts
            facts={[
              [t.place, nameOf(cat)],
              [t.does, c.activities[cat.activity]],
              ...(cat.ends_at ? [[t.lastDay, format.date(cat.ends_at)] as [string, string]] : []),
              ...(cat.hidden_reason !== null ? [[t.reason, <span key="reason" dir="auto">{post.reasons[cat.hidden_reason] ?? cat.hidden_reason}</span>] as [string, ReactNode]] : []),
            ]}
          />
          {live && (
            <div className="mt-5 flex flex-wrap gap-2">
              <Button variant="plain" aria-label={t.changeOf(cat.name)} onClick={() => setOpen("change")}>
                {t.change}
              </Button>
              {cat.hidden_reason === null ? (
                <Button variant="plain" aria-label={care.hideOf(cat.name)} onClick={() => setOpen("hide")}>
                  {care.hide}
                </Button>
              ) : (
                <Button variant="plain" aria-label={care.unhideOf(cat.name)} onClick={() => setOpen("unhide")}>
                  {care.unhide}
                </Button>
              )}
              <ButtonLink variant="plain" href={placePath(cat)}>
                {t.seeOnMap}
              </ButtonLink>
            </div>
          )}
          {open && <CatActionDialog cat={cat} what={open} onClose={() => setOpen(null)} onDone={onChange} />}
        </>
      )}
    </section>
  );
}

const Facts = ({ facts }: { facts: [label: string, value: ReactNode][] }) => (
  <dl className="grid grid-cols-[max-content_1fr] gap-x-6 gap-y-2 [overflow-wrap:anywhere]">
    {facts.map(([label, value]) => (
      <div key={label} className="contents">
        <dt className="text-muted">{label}</dt>
        <dd>{value}</dd>
      </div>
    ))}
  </dl>
);

function Story({ events }: Pick<AdminDonationDetail, "events">) {
  const t = useMessages(donationMessages);
  const post = useMessages(contentMessages);
  const format = useFormat();
  return (
    <section className="card lg:col-span-2">
      <h2 className="mb-3 text-lg">{t.story}</h2>
      <ol className="grid gap-4 border-s-2 border-line ps-5">
        {events.map((event, i) => (
          <li key={i} className="relative [overflow-wrap:anywhere]">
            <span aria-hidden className="absolute -start-[27px] top-1.5 size-3 rounded-full border-2 border-paper bg-teal" />
            <span dir="auto">{t.events[event.what](post.reasons[event.text] ?? event.text)}</span>
            <span className="block text-sm text-muted">
              <time dateTime={event.at}>{format.date(event.at)}</time> {event.by && t.by(event.by)}
            </span>
          </li>
        ))}
      </ol>
    </section>
  );
}
