"use client";

import { PencilSquareIcon } from "@heroicons/react/24/outline";
import { useState } from "react";
import { Button } from "@/components/Button";
import { EmptyState } from "@/components/EmptyState";
import { SelectField } from "@/components/Field";
import { SearchField } from "@/components/SearchField";
import { shared } from "@/components/messages";
import { Loading, LoadError } from "@/components/Status";
import { useToast } from "@/components/Toast";
import { useErrorText } from "@/components/useErrorText";
import { useGate } from "@/components/useGate";
import { useMessages } from "@/lib/i18n/client";
import { placeApi } from "@/features/cities/cities";
import type { Content, PlaceRef, PostKind, SortKey } from "@/lib/types";
import { useDelayed } from "@/lib/useDelayed";
import { useFilter } from "@/lib/useFilter";
import { usePages } from "@/lib/usePages";
import { contentMessages } from "./messages";
import { PostCard } from "./PostCard";
import { WriteDialog } from "./WriteDialog";

export const postsApi = (place: PlaceRef, kind: PostKind | "" = "", sort: SortKey = "hot", search = "") => `${placeApi(place)}/contents?kind=${kind}&sort=${sort}&query=${encodeURIComponent(search)}`;

/** What people wrote about one neighbourhood. */
export function PostList({ place, onNote }: { place: PlaceRef; /** Called when a new safety note may change the summary. */ onNote: () => void }) {
  const t = useMessages(contentMessages);
  const gate = useGate();
  const [kind, setKind] = useFilter<PostKind | "">("kind", "");
  const [sort, setSort] = useFilter<SortKey>("sort", "hot");
  const [query, setQuery] = useFilter("q", "");
  const search = useDelayed(query.trim());
  const [writing, setWriting] = useState(false);
  const pages = usePages<Content>(postsApi(place, kind, sort, search));

  return (
    <>
      <div className="grid grid-cols-2 items-end gap-3">
        <SearchField label={t.search} value={query} onChange={setQuery} className="col-span-2" />
        <SelectField label={t.filter} value={kind} onChange={(e) => setKind(e.target.value as PostKind | "")}>
          <option value="">{t.all}</option>
          {Object.entries(t.kinds).map(([key, label]) => (
            <option key={key} value={key}>
              {label}
            </option>
          ))}
        </SelectField>
        <SelectField label={t.sort} value={sort} onChange={(e) => setSort(e.target.value as SortKey)}>
          {Object.entries(t.sorts).map(([key, label]) => (
            <option key={key} value={key}>
              {label}
            </option>
          ))}
        </SelectField>
        <Button className="col-span-2" onClick={() => gate(() => setWriting(true))}>
          <PencilSquareIcon className="size-5" />
          {t.write}
        </Button>
      </div>
      <Posts pages={pages} empty={search ? t.noMatch : kind ? t.emptyFilter : t.empty} />
      {writing && (
        <WriteDialog
          place={place}
          onClose={() => setWriting(false)}
          onCreated={(content) => {
            if (content.kind === "note") onNote();
            setQuery("");
            if (kind && kind !== content.kind) setKind("");
            else pages.update((items) => [content, ...items]);
          }}
        />
      )}
    </>
  );
}

/** A list of posts with a button for more. */
export function Posts({ pages, empty, withPlace }: { pages: ReturnType<typeof usePages<Content>>; empty: string; withPlace?: boolean }) {
  const s = useMessages(shared);
  const toast = useToast();
  const errorText = useErrorText();
  const { items, error, reload, hasMore, loadMore, loadingMore, update } = pages;
  if (error) return <LoadError error={error} retry={reload} />;
  if (!items) return <Loading />;
  if (!items.length) return <EmptyState title={empty} />;

  // A deleted post stays while it has replies, because they are read under it. A list of replies has nothing under them.
  const change = (next: Content) =>
    update((all) => (next.status === "deleted" && (next.kind === "comment" || next.reply_count === 0) ? all.filter((item) => item.id !== next.id) : all.map((item) => (item.id === next.id ? next : item))));
  return (
    <>
      {items.map((content) => (
        <PostCard key={content.id} content={content} onChange={change} withPlace={withPlace} />
      ))}
      {hasMore && (
        <Button variant="plain" className="mt-4 w-full" disabled={loadingMore} onClick={() => loadMore().catch((problem) => toast(errorText(problem)))}>
          {s.more}
        </Button>
      )}
    </>
  );
}
