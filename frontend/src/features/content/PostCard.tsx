"use client";

import { PhotoIcon } from "@heroicons/react/24/outline";
import Link from "next/link";
import { useCallback, useState, useSyncExternalStore, type ReactNode } from "react";
import { useGate } from "@/components/useGate";
import { placePath } from "@/features/cities/cities";
import { useFullPlaceName, usePlaceName } from "@/features/map/usePlaceName";
import { useSafety } from "@/features/safety/useSafety";
import { can } from "@/lib/access";
import { useFormat, useLocale, useMessages } from "@/lib/i18n/client";
import { useFreshAnswers } from "@/lib/saved";
import { useSession } from "@/lib/session";
import type { Content } from "@/lib/types";
import { DeleteDialog, EditDialog, ModerateDialog, ReportDialog } from "./dialogs";
import { contentMessages } from "./messages";
import { shared } from "@/components/messages";
import { useShare } from "@/components/useShare";
import { Thread } from "./Thread";
import { VoteBox } from "./VoteBox";

type Props = {
  content: Content;
  onChange: (content: Content) => void;
  /** Shows the neighbourhood's name, for lists that mix places. */
  withPlace?: boolean;
  /** Shows the replies from the start. */
  expanded?: boolean;
};

/** One post with its votes, actions and replies. A reply in a list of its own links to its conversation instead. */
export function PostCard({ content, onChange, withPlace, expanded = false }: Props) {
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
        details={
          <>
            {content.kind !== "comment" && <span>{t.kinds[content.kind]}</span>}
            {withPlace && (
              <Link href={placePath(content)} className="link inline-flex min-h-6 items-center">
                {fullNameOf(content)}
              </Link>
            )}
          </>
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

/** The part that posts and replies share. */
export function Entry({ content, onChange, details, actions }: { content: Content; onChange: (content: Content) => void; details?: ReactNode; actions?: ReactNode }) {
  const t = useMessages(contentMessages);
  const format = useFormat();
  const me = useSession();
  const gate = useGate();
  const [dialog, setDialog] = useState<"edit" | "delete" | "report" | "moderate" | null>(null);
  const close = () => setDialog(null);
  const mine = me !== null && content.author?.id === me.id;

  const moderator = can(me, "content.moderate", content.city_slug);
  const moderate = dialog === "moderate" && <ModerateDialog content={content} onClose={close} onSaved={onChange} />;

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
      <VoteBox content={content} mine={mine} onChange={(vote) => onChange({ ...content, ...vote })} />
      <div className="min-w-0 text-[15px] [overflow-wrap:anywhere]">
        {content.title && (
          <h3 dir="auto" className="text-base leading-snug">
            {content.title}
          </h3>
        )}
        {content.option_ids.length > 0 && <NoteChoices ids={content.option_ids} />}
        {content.url && <PostPhoto key={content.url} url={content.url} alt={content.title || t.photo} />}
        {content.body && (
          <p dir="auto" className="whitespace-pre-line text-muted">
            {content.body}
          </p>
        )}
        <div className="mt-1 flex flex-wrap items-center gap-x-3.5 text-[13px] text-muted">
          {content.author ? (
            <Link href={`/users/${content.author.id}`} className="inline-flex min-h-6 items-center gap-1 font-semibold hover:text-ink hover:underline">
              <bdi>{content.author.display_name}</bdi>
              {mine && <span>({t.you})</span>}
            </Link>
          ) : (
            <span>{t.formerMember}</span>
          )}
          {details}
          <time dateTime={content.created_at}>{format.date(content.created_at)}</time>
          {content.edited_at && <span>{t.edited}</span>}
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
      {dialog === "edit" && <EditDialog content={content} onClose={close} onSaved={onChange} />}
      {dialog === "delete" && <DeleteDialog content={content} onClose={close} onDeleted={() => onChange({ ...content, status: "deleted" })} />}
      {moderate}
      {dialog === "report" && <ReportDialog about="contents" id={content.id} onClose={close} />}
    </div>
  );
}

/** A photo from any site. It tells when it cannot load, also when that happened before React started. */
export function Photo({ url, alt, lazy, onFail }: { url: string; alt: string; lazy?: boolean; onFail: () => void }) {
  const check = (image: HTMLImageElement | null) => {
    if (image?.complete && image.naturalWidth === 0) onFail();
  };
  return (
    // The image optimiser cannot know the address in advance.
    // eslint-disable-next-line @next/next/no-img-element
    <img ref={check} src={url} alt={alt} loading={lazy ? "lazy" : undefined} referrerPolicy="no-referrer" onError={onFail} className="my-2 max-h-72 w-full rounded-lg bg-line object-cover" />
  );
}

function PostPhoto({ url, alt }: { url: string; alt: string }) {
  const [failed, setFailed] = useState(false);
  useFreshAnswers(url, failed, useCallback(() => setFailed(false), []));
  return failed ? <MissingPhoto url={url} /> : <Photo url={url} alt={alt} lazy onFail={() => setFailed(true)} />;
}

const watchConnection = (tell: () => void) => {
  window.addEventListener("online", tell);
  window.addEventListener("offline", tell);
  return () => {
    window.removeEventListener("online", tell);
    window.removeEventListener("offline", tell);
  };
};

function MissingPhoto({ url }: { url: string }) {
  const t = useMessages(contentMessages);
  const s = useMessages(shared);
  const online = useSyncExternalStore(watchConnection, () => navigator.onLine, () => true);
  return (
    <div className="my-2 flex min-h-24 items-center gap-3 rounded-lg bg-wash px-4 py-3">
      <PhotoIcon className="size-7 shrink-0 text-muted" />
      <div>
        <p>{online ? t.photoMissing : s.needsConnection}</p>
        <a href={url} target="_blank" rel="noopener noreferrer nofollow ugc" className="link inline-flex min-h-11 items-center">
          {t.openPhoto}
        </a>
      </div>
    </div>
  );
}

function NoteChoices({ ids }: { ids: number[] }) {
  const { describe } = useSafety();
  const list = new Intl.ListFormat(useLocale(), { type: "unit", style: "short" });
  return <h3 className="text-base leading-snug">{list.format(describe(ids))}</h3>;
}
