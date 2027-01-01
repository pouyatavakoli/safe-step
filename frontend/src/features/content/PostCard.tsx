"use client";

import Link from "next/link";
import { useState, type ReactNode } from "react";
import { useGate } from "@/components/useGate";
import { placePath } from "@/features/cities/cities";
import { useFullPlaceName, usePlaceName } from "@/features/map/usePlaceName";
import { AspectChips } from "@/features/reviews/AspectChips";
import { ReviewImages } from "@/features/reviews/ReviewImages";
import { can } from "@/lib/access";
import { useFormat, useMessages } from "@/lib/i18n/client";
import { useSession } from "@/lib/session";
import type { Content } from "@/lib/types";
import { DeleteDialog, EditReplyDialog, ModerateDialog, ReportDialog } from "./dialogs";
import { contentMessages } from "./messages";
import { shared } from "@/components/messages";
import { useShare } from "@/components/useShare";
import { Thread } from "./Thread";
import { VoteBox } from "./VoteBox";
import { WriteDialog } from "./WriteDialog";

type Props = {
  content: Content;
  onChange: (content: Content) => void;
  /** Called when the scores of the neighbourhood may have changed. */
  onScores?: () => void;
  /** Shows the neighbourhood's name, for lists that mix places. */
  withPlace?: boolean;
  /** Shows the replies from the start. */
  expanded?: boolean;
};

/** One review with its votes, actions and replies. A reply in a list of its own links to its conversation instead. */
export function PostCard({ content, onChange, onScores, withPlace, expanded = false }: Props) {
  const t = useMessages(contentMessages);
  const format = useFormat();
  const nameOf = usePlaceName();
  const fullNameOf = useFullPlaceName();
  const share = useShare();
  const s = useMessages(shared);
  const [open, setOpen] = useState(expanded);
  return (
    <article className="border-b border-line py-4">
      <Entry
        content={content}
        onChange={onChange}
        onScores={onScores}
        details={
          withPlace && (
            <Link href={placePath(content)} className="link inline-flex min-h-6 items-center">
              {fullNameOf(content)}
            </Link>
          )
        }
        actions={
          content.kind === "comment" ? (
            <>
              <span>{t.answers(content.reply_count, format.number(content.reply_count))}</span>
              <Link href={`/posts/${content.root_id}`} className="link inline-flex min-h-8 items-center">
                {t.openConversation}
              </Link>
            </>
          ) : (
            <>
              <ActionButton onClick={() => setOpen(!open)} expanded={open}>
                {t.replies(content.reply_count, format.number(content.reply_count))}
              </ActionButton>
              {content.status === "visible" && <ActionButton onClick={() => void share(`/posts/${content.id}`, content.title || nameOf(content))}>{s.share}</ActionButton>}
            </>
          )
        }
      />
      {open && <Thread root={content} onCount={(reply_count) => onChange({ ...content, reply_count })} />}
    </article>
  );
}

export function ActionButton({ onClick, expanded, children }: { onClick: () => void; expanded?: boolean; children: ReactNode }) {
  return (
    <button type="button" aria-expanded={expanded} onClick={onClick} className="min-h-8 font-semibold hover:text-ink hover:underline">
      {children}
    </button>
  );
}

type EntryProps = { content: Content; onChange: (content: Content) => void; onScores?: () => void; details?: ReactNode; actions?: ReactNode };

/** The part that reviews and replies share. */
export function Entry({ content, onChange, onScores, details, actions }: EntryProps) {
  const t = useMessages(contentMessages);
  const format = useFormat();
  const me = useSession();
  const gate = useGate();
  const [dialog, setDialog] = useState<"edit" | "delete" | "report" | "moderate" | null>(null);
  const close = () => setDialog(null);
  const mine = me !== null && content.author?.id === me.id;

  // Only stars count for a score.
  const voted = () => content.aspects.length > 0 && onScores?.();
  const saved = (next: Content) => {
    onChange(next);
    if (content.aspects.length || next.aspects.length) onScores?.();
  };

  const moderator = can(me, "content.moderate", content.city_slug);
  const moderate = dialog === "moderate" && <ModerateDialog content={content} onClose={close} onSaved={saved} />;

  if (content.status !== "visible") {
    return (
      <div className="text-[15px] text-muted">
        <p className="italic">{content.status === "removed" ? t.removed : t.deleted}</p>
        <div className="flex gap-x-4 text-[13px]">
          {actions}
          {moderator && content.status === "removed" && <ActionButton onClick={() => setDialog("moderate")}>{t.restore}</ActionButton>}
        </div>
        {moderate}
      </div>
    );
  }
  return (
    <div className="grid grid-cols-[42px_minmax(0,1fr)] gap-3.5">
      <VoteBox content={content} mine={mine} onChange={(vote) => onChange({ ...content, ...vote })} onSaved={voted} />
      <div className="min-w-0 text-[15px] [overflow-wrap:anywhere]">
        {content.title && (
          <h3 dir="auto" className="text-base leading-snug">
            {content.title}
          </h3>
        )}
        <AspectChips aspects={content.aspects} />
        {content.body && (
          <p dir="auto" className="whitespace-pre-line text-muted">
            {content.body}
          </p>
        )}
        <ReviewImages images={content.images} />
        <div className="mt-1 flex flex-wrap items-center gap-x-3.5 text-[13px] text-muted">
          {content.author ? (
            <Link href={`/users/${content.author.id}`} className="inline-flex min-h-6 items-center gap-1 font-semibold hover:text-ink hover:underline">
              <bdi>{content.author.display_name}</bdi>
              {mine && <span>({t.you})</span>}
            </Link>
          ) : (
            <span>{content.anonymous ? t.unnamed : t.formerMember}</span>
          )}
          {details}
          <time dateTime={content.created_at}>{format.date(content.created_at)}</time>
          {content.edited_at && <span>{t.edited}</span>}
          {mine && content.anonymous && <span>{t.unnamedToOthers}</span>}
        </div>
        <div className="flex flex-wrap items-center gap-x-4 text-[13px] text-muted">
          {actions}
          {mine ? (
            <>
              <ActionButton onClick={() => gate(() => setDialog("edit"))}>{t.edit}</ActionButton>
              <ActionButton onClick={() => gate(() => setDialog("delete"))}>{t.delete}</ActionButton>
            </>
          ) : (
            <>
              <ActionButton onClick={() => gate(() => setDialog("report"))}>{t.report}</ActionButton>
              {moderator && <ActionButton onClick={() => setDialog("moderate")}>{t.remove}</ActionButton>}
            </>
          )}
        </div>
      </div>
      {dialog === "edit" &&
        (content.kind === "comment" ? <EditReplyDialog content={content} onClose={close} onSaved={onChange} /> : <WriteDialog place={content} review={content} onClose={close} onSaved={saved} />)}
      {dialog === "delete" && <DeleteDialog content={content} onClose={close} onDeleted={() => saved({ ...content, status: "deleted" })} />}
      {moderate}
      {dialog === "report" && <ReportDialog about="contents" id={content.id} onClose={close} />}
    </div>
  );
}
