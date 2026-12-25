"use client";

import { BackButton } from "@/components/BackButton";
import { ChatBubbleLeftRightIcon, CheckBadgeIcon, ClockIcon, EyeSlashIcon, EnvelopeOpenIcon, TrashIcon } from "@heroicons/react/24/outline";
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

const icons = { reply: ChatBubbleLeftRightIcon, post_removed: TrashIcon, cat_hidden: EyeSlashIcon, cat_leaving: ClockIcon, application_approved: CheckBadgeIcon, application_rejected: EnvelopeOpenIcon };

function Row({ item }: { item: Notification }) {
  const t = useMessages(notificationMessages);
  const format = useFormat();
  const nameOf = usePlaceName();
  const Icon = icons[item.kind];
  const place = item.place ? nameOf(item.place) : "";
  const title = item.kind === "reply" ? t.reply(item.actor?.display_name ?? t.someone, place) : item.kind === "post_removed" || item.kind === "cat_hidden" ? t[item.kind](place) : item.kind === "cat_leaving" ? t.cat_leaving(item.text, place) : t[item.kind];
  const href = item.kind === "reply" ? `/posts/${item.content_id}` : item.kind.startsWith("cat_") ? "/account?tab=cats" : item.kind === "application_approved" ? "/admin" : item.kind === "application_rejected" ? "/account" : "/rules";
  return (
    <li>
      <Link href={href} className={`flex gap-3.5 rounded-xl border bg-paper p-4 hover:border-teal ${item.read ? "border-line" : "border-teal"}`}>
        <Icon className="mt-0.5 size-6 shrink-0 text-teal" />
        <span className="min-w-0 [overflow-wrap:anywhere]">
          <strong className="block">{title}</strong>{" "}
          {item.text && item.kind !== "cat_leaving" && (
            <span dir="auto" className="block text-[15px] text-muted">
              {item.kind === "post_removed" || item.kind === "cat_hidden" ? t.reason(item.text) : item.text}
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
