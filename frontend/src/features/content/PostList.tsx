"use client";

import { PencilSquareIcon, ShareIcon, XMarkIcon } from "@heroicons/react/24/outline";
import { useEffect, useRef, useState } from "react";
import { Button } from "@/components/Button";
import { EmptyState } from "@/components/EmptyState";
import { SelectField } from "@/components/Field";
import { SearchField } from "@/components/SearchField";
import { shared } from "@/components/messages";
import { Loading, LoadError } from "@/components/Status";
import { useToast } from "@/components/Toast";
import { useErrorText } from "@/components/useErrorText";
import { useGate } from "@/components/useGate";
import { useShare } from "@/components/useShare";
import { useFullPlaceName } from "@/features/map/usePlaceName";
import { useAspectName, useAspects } from "@/features/reviews/useAspects";
import { useFormat, useMessages } from "@/lib/i18n/client";
import { placeApi, placePath } from "@/features/cities/cities";
import type { Content, PlaceRef, SortKey } from "@/lib/types";
import { useDelayed } from "@/lib/useDelayed";
import { useFilter } from "@/lib/useFilter";
import { usePages } from "@/lib/usePages";
import { contentMessages } from "./messages";
import { PostCard } from "./PostCard";
import { WriteDialog } from "./WriteDialog";

export const postsApi = (place: PlaceRef, aspect = "", sort: SortKey = "hot", search = "") =>
  `${placeApi(place)}/contents?sort=${sort}&query=${encodeURIComponent(search)}${aspect && `&aspect=${encodeURIComponent(aspect)}`}`;

type Props = {
  place: PlaceRef;
  /** The key of an aspect. Only reviews that rate it are shown. */
  aspect?: string;
  onAspect?: (key: string) => void;
  /** Called when the scores may have changed. */
  onScores?: () => void;
};

/** The reviews of one neighbourhood, with the buttons to write and to share. */
export function PostList({ place, aspect = "", onAspect, onScores }: Props) {
  const t = useMessages(contentMessages);
  const s = useMessages(shared);
  const format = useFormat();
  const gate = useGate();
  const share = useShare();
  const nameOf = useFullPlaceName();
  const aspectName = useAspectName();
  const { aspects } = useAspects();
  const [sort, setSort] = useFilter<SortKey>("sort", "hot");
  const [query, setQuery] = useFilter("q", "");
  const search = useDelayed(query.trim());
  const [writing, setWriting] = useState(false);
  const pages = usePages<Content>(postsApi(place, aspect, sort, search));
  const chosen = aspects?.find((one) => one.key === aspect);
  const chosenName = chosen ? aspectName(chosen) : aspect;

  // The row that was pressed is far above the list, so the filter moves to the middle, with its first reviews below it. A link that names one does not move the page.
  const chip = useRef<HTMLDivElement>(null);
  const before = useRef(aspect);
  useEffect(() => {
    if (aspect && aspect !== before.current) chip.current?.scrollIntoView?.({ block: "center" });
    before.current = aspect;
  }, [aspect]);

  // A link such as /tehran?place=bazaar&rate=1 opens the window for a review once.
  const [asked, setAsked] = useFilter("rate", "");
  const opened = useRef(false);
  useEffect(() => {
    if (asked !== "1" || opened.current) return;
    opened.current = true;
    gate(() => setWriting(true));
  }, [asked, gate]);

  return (
    <>
      <div className="flex flex-wrap gap-2">
        <Button onClick={() => gate(() => setWriting(true))}>
          <PencilSquareIcon className="size-5" />
          {t.write}
        </Button>
        <Button variant="plain" onClick={() => void share(placePath(place), nameOf(place))}>
          <ShareIcon className="size-5" />
          {s.share}
        </Button>
      </div>
      <div className="mt-5 grid grid-cols-[minmax(0,1fr)_8.5rem] items-end gap-3">
        <SearchField label={t.search} value={query} onChange={setQuery} />
        <SelectField label={t.sort} value={sort} onChange={(e) => setSort(e.target.value as SortKey)}>
          {Object.entries(t.sorts).map(([key, label]) => (
            <option key={key} value={key}>
              {label}
            </option>
          ))}
        </SelectField>
      </div>
      <div ref={chip} className={aspect ? "mt-3 flex flex-wrap items-center gap-x-3 gap-y-1" : ""}>
        {aspect && (
          <button
            type="button"
            aria-label={t.clearAspect(chosenName)}
            title={t.clearAspect(chosenName)}
            onClick={() => onAspect?.("")}
            className="inline-flex min-h-11 items-center gap-1.5 rounded-lg bg-ink px-3 text-[15px] font-semibold text-white hover:bg-ink/85"
          >
            <span>{t.onlyAspect(chosenName)}</span>
            <XMarkIcon className="size-5" />
          </button>
        )}
        <p role="status" className="text-sm text-muted empty:hidden">
          {aspect && pages.items && t.found(pages.total, format.number(pages.total))}
        </p>
      </div>
      <Posts pages={pages} empty={search ? t.noMatch : aspect ? t.emptyFilter(chosenName) : t.empty} onScores={onScores} />
      {writing && (
        <WriteDialog
          place={place}
          onClose={() => {
            setWriting(false);
            if (asked) setAsked("");
          }}
          onSaved={(content) => {
            if (content.aspects.length) onScores?.();
            // Writers see their own review first, so a filter that would hide it goes away.
            const hides = query.trim() !== "" || (aspect !== "" && !content.aspects.some(({ key }) => key === aspect));
            if (!hides) return pages.update((items) => [content, ...items]);
            setQuery("");
            onAspect?.("");
            setSort("new");
          }}
        />
      )}
    </>
  );
}

/** A list of reviews or replies with a button for more. */
export function Posts({ pages, empty, withPlace, onScores }: { pages: ReturnType<typeof usePages<Content>>; empty: string; withPlace?: boolean; onScores?: () => void }) {
  const s = useMessages(shared);
  const toast = useToast();
  const errorText = useErrorText();
  const { items, error, reload, hasMore, loadMore, loadingMore, update } = pages;
  if (error) return <LoadError error={error} retry={reload} />;
  if (!items) return <Loading />;
  if (!items.length) return <EmptyState title={empty} />;

  // A deleted review stays while it has replies, because they are read under it. A list of replies has nothing under them.
  const change = (next: Content) =>
    update((all) => (next.status === "deleted" && (next.kind === "comment" || next.reply_count === 0) ? all.filter((item) => item.id !== next.id) : all.map((item) => (item.id === next.id ? next : item))));
  return (
    <>
      {items.map((content) => (
        <PostCard key={content.id} content={content} onChange={change} onScores={onScores} withPlace={withPlace} />
      ))}
      {hasMore && (
        <Button variant="plain" className="mt-4 w-full" disabled={loadingMore} onClick={() => loadMore().catch((problem) => toast(errorText(problem)))}>
          {s.more}
        </Button>
      )}
    </>
  );
}
