"use client";

import { BackButton } from "@/components/BackButton";
import { ChatBubbleLeftRightIcon, CheckBadgeIcon, FlagIcon, PencilSquareIcon, ClockIcon, EyeSlashIcon, EnvelopeOpenIcon, TrashIcon } from "@heroicons/react/24/outline";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { useEffect, useRef } from "react";
import { Badge } from "@/components/Badge";
import { Button } from "@/components/Button";
import { EmptyState } from "@/components/EmptyState";
import { shared } from "@/components/messages";
import { Loading, LoadError } from "@/components/Status";
import { useToast } from "@/components/Toast";
import { useErrorText } from "@/components/useErrorText";
import { contentMessages } from "@/features/content/messages";
import { usePlaceName } from "@/features/map/usePlaceName";
import { api } from "@/lib/api";
import { useFormat, useMessages } from "@/lib/i18n/client";
import type { Notification } from "@/lib/types";
import { usePages } from "@/lib/usePages";
import { notificationMessages } from "./messages";

/** News about a person's own posts and applications. Opening the page marks everything as read. */
export function Notifications() {
  const t = useMessages(notificationMessages);
  const s = useMessages(shared);
  const router = useRouter();
  const toast = useToast();
  const errorText = useErrorText();
  const { items, error, reload, hasMore, loadMore, loadingMore } = usePages<Notification>("/notifications?");
  const marked = useRef(false);

  useEffect(() => {
    if (marked.current || !items?.some((item) => !item.read)) return;
    marked.current = true;
    // The list keeps its "new" marks for this visit. Only the number in the header changes.
    api.post("/notifications/read").then(() => router.refresh(), () => (marked.current = false));
  }, [items, router]);

  return (
    <main id="main" className="page max-w-[760px]">
      <BackButton to="/account" />
      <h1 className="text-3xl">{t.title}</h1>
      {error ? (
        <LoadError error={error} retry={reload} />
      ) : !items ? (
        <Loading />
      ) : !items.length ? (
        <EmptyState title={t.empty} />
      ) : (
        <ul className="mt-5 grid gap-2.5">
          {items.map((item) => (
            <Row key={item.id} item={item} />
          ))}
        </ul>
      )}
      {hasMore && (
        <Button variant="plain" className="mt-4 w-full" disabled={loadingMore} onClick={() => loadMore().catch((problem) => toast(errorText(problem)))}>
          {s.more}
        </Button>
      )}
    </main>
  );
}

const icons = { reply: ChatBubbleLeftRightIcon, post_removed: TrashIcon, report_upheld: FlagIcon, report_dismissed: FlagIcon, donation_deleted: TrashIcon, cat_changed: PencilSquareIcon, cat_hidden: EyeSlashIcon, cat_leaving: ClockIcon, application_approved: CheckBadgeIcon, application_rejected: EnvelopeOpenIcon };

function Row({ item }: { item: Notification }) {
  const c = useMessages(contentMessages);
  const t = useMessages(notificationMessages);
  const format = useFormat();
  const nameOf = usePlaceName();
  const Icon = icons[item.kind];
  const place = item.place ? nameOf(item.place) : "";
  const titles: Record<Notification["kind"], string> = {
    reply: t.reply(item.actor?.display_name ?? t.someone, place),
    post_removed: t.post_removed(place),
    report_upheld: t.report_upheld(item.text),
    report_dismissed: t.report_dismissed(item.text),
    donation_deleted: t.donation_deleted,
    cat_changed: t.cat_changed(item.text, place),
    cat_hidden: t.cat_hidden(place),
    cat_leaving: t.cat_leaving(item.text, place),
    application_approved: t.application_approved,
    application_rejected: t.application_rejected,
  };
  const pages: Partial<Record<Notification["kind"], string>> = { reply: `/posts/${item.content_id}`, application_approved: "/admin", application_rejected: "/account", donation_deleted: "/account?tab=cats", cat_changed: "/account?tab=cats", cat_hidden: "/account?tab=cats", cat_leaving: "/account?tab=cats" };
  const href = pages[item.kind] ?? "/rules";
  // An admin may choose one of the known reasons or write their own.
  const why = ["post_removed", "cat_hidden", "donation_deleted"].includes(item.kind);
  const below = why ? t.reason(c.reasons[item.text] ?? item.text) : item.kind === "reply" ? item.text : "";
  return (
    <li>
      <Link href={href} className={`flex gap-3.5 rounded-xl border bg-paper p-4 hover:border-teal ${item.read ? "border-line" : "border-teal"}`}>
        <Icon className="mt-0.5 size-6 shrink-0 text-teal" />
        <span className="min-w-0 [overflow-wrap:anywhere]">
          <strong className="block">{titles[item.kind]}</strong>{" "}
          {item.post && (
            <span className="block text-[15px]">
              {item.post.kind === "comment" ? t.aReply : c.kinds[item.post.kind]}
              {item.post.text && (
                <>
                  : <bdi dir="auto">{item.post.text}</bdi>
                </>
              )}
            </span>
          )}{" "}
          {below && (
            <span dir="auto" className="block text-[15px] text-muted">
              {below}
            </span>
          )}{" "}
          <time dateTime={item.created_at} className="text-sm text-muted">
            {format.date(item.created_at)}
          </time>
        </span>{" "}
        {!item.read && (
          <span className="ms-auto">
            <Badge tone="ok">{t.isNew}</Badge>
          </span>
        )}
      </Link>
    </li>
  );
}
