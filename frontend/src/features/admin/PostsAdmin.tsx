"use client";

import Link from "next/link";
import { useState } from "react";
import { Badge } from "@/components/Badge";
import { Button } from "@/components/Button";
import { EmptyState } from "@/components/EmptyState";
import { Select } from "@/components/Field";
import { Pager } from "@/components/Pager";
import { Marked, SearchField } from "@/components/SearchField";
import { Loading, LoadError } from "@/components/Status";
import { Table } from "@/components/Table";
import { useCityName } from "@/features/cities/useCityName";
import { ModerateDialog } from "@/features/content/dialogs";
import { contentMessages } from "@/features/content/messages";
import { useFullPlaceName } from "@/features/map/usePlaceName";
import { useSafety } from "@/features/safety/useSafety";
import { can } from "@/lib/access";
import { useFormat, useLocale, useMessages } from "@/lib/i18n/client";
import { useSession } from "@/lib/session";
import type { City, Content, Page } from "@/lib/types";
import { useApi } from "@/lib/useApi";
import { useDelayed } from "@/lib/useDelayed";
import { useFilter } from "@/lib/useFilter";
import { AdminPage } from "./AdminShell";
import { moderationMessages } from "./moderationMessages";

const pageSize = 20;

export function PostsAdmin() {
  const t = useMessages(moderationMessages);
  const allowed = can(useSession(), "content.moderate");
  return (
    <AdminPage title={t.allPosts} needs="content.moderate">
      {allowed && <AllPosts />}
    </AdminPage>
  );
}

/** Every post and reply in the cities of this admin, the newest first. */
function AllPosts() {
  const t = useMessages(moderationMessages);
  const c = useMessages(contentMessages);
  const format = useFormat();
  const me = useSession();
  const cityName = useCityName();
  const nameOf = useFullPlaceName();
  const { describe } = useSafety();
  const list = new Intl.ListFormat(useLocale(), { type: "unit", style: "short" });
  const [query, setQuery] = useFilter("q", "");
  const [kind, setKind] = useFilter("kind", "");
  const [status, setStatus] = useFilter("status", "");
  const [city, setCity] = useFilter("city", "");
  const [page, setPage] = useState(0);
  const [chosen, setChosen] = useState<Content | null>(null);
  const search = useDelayed(query.trim());
  const cities = useApi<City[]>("/cities").data?.filter((one) => one.total_count > 0 && can(me, "content.moderate", one.slug)) ?? [];
  const { data, error, reload } = useApi<Page<Content>>(`/admin/contents?${new URLSearchParams({ query: search, kind, status, city, limit: String(pageSize), offset: String(page * pageSize) })}`);
  const filter = (set: (value: string) => void) => (value: string) => {
    set(value);
    setPage(0);
  };
  const titleOf = (post: Content) => post.title || list.format(describe(post.option_ids)) || post.body || c.kinds.photo;

  return (
    <>
      <div className="mb-4 grid gap-2.5 min-[360px]:grid-cols-2 sm:flex sm:flex-wrap">
        <SearchField label={t.searchPosts} value={query} onChange={filter(setQuery)} className="w-full min-[360px]:max-sm:col-span-2 sm:max-w-80" />
        <Select aria-label={c.filter} value={kind} onChange={(event) => filter(setKind)(event.target.value)} className="min-[360px]:max-sm:col-span-2">
          <option value="">{c.all}</option>
          {Object.entries({ ...c.kinds, comment: t.reply }).map(([key, label]) => (
            <option key={key} value={key}>
              {label}
            </option>
          ))}
        </Select>
        <Select aria-label={t.status} value={status} onChange={(event) => filter(setStatus)(event.target.value)} className={cities.length > 1 ? "" : "min-[360px]:max-sm:col-span-2"}>
          <option value="">{t.everyStatus}</option>
          <option value="visible">{t.visible}</option>
          <option value="removed">{t.hiddenPost}</option>
        </Select>
        {cities.length > 1 && (
          <Select aria-label={t.place} value={city} onChange={(event) => filter(setCity)(event.target.value)}>
            <option value="">{t.everyCity}</option>
            {cities.map((one) => (
              <option key={one.slug} value={one.slug}>
                {cityName(one)}
              </option>
            ))}
          </Select>
        )}
      </div>
      {error ? (
        <LoadError error={error} retry={reload} />
      ) : !data ? (
        <Loading />
      ) : !data.items.length ? (
        <div className="card">
          <EmptyState title={t.noPosts} />
        </div>
      ) : (
        <>
          <Table
            label={t.allPosts}
            head={
              <>
                {[t.post, t.writer, t.place, t.date, t.score, t.status].map((label) => (
                  <th key={label} scope="col">
                    {label}
                  </th>
                ))}
                <th scope="col">
                  <span className="sr-only">{t.actions}</span>
                </th>
              </>
            }
          >
            {data.items.map((post) => {
              const title = titleOf(post);
              const visible = post.status === "visible";
              return (
                <tr key={post.id}>
                  <th scope="row" className="[.data-table:not(.is-cards)_&]:min-w-56 [.data-table:not(.is-cards)_&]:max-w-96">
                    <span className="block text-[13px] font-normal text-muted">{post.kind === "comment" ? t.reply : c.kinds[post.kind]}</span>
                    <span className="line-clamp-3 whitespace-normal">
                      {visible ? (
                        <Link href={`/posts/${post.root_id ?? post.id}`} className="block min-h-6 hover:underline">
                          <bdi>
                            <Marked text={title} query={query} />
                          </bdi>
                        </Link>
                      ) : (
                        <bdi>
                          <Marked text={title} query={query} />
                        </bdi>
                      )}
                    </span>
                  </th>
                  <td data-label={t.writer}>
                    {post.author ? (
                      <Link href={`/users/${post.author.id}`} className="link inline-flex min-h-6 items-center">
                        <bdi>{post.author.display_name}</bdi>
                      </Link>
                    ) : (
                      c.formerMember
                    )}
                  </td>
                  <td data-label={t.place}>{nameOf(post)}</td>
                  <td data-label={t.date}>{format.date(post.created_at)}</td>
                  <td data-label={t.score}>{format.number(post.score)}</td>
                  <td data-label={t.status}>
                    <Badge tone={visible ? "ok" : "bad"}>{visible ? t.visible : t.hiddenPost}</Badge>
                  </td>
                  <td className="actions">
                    <Button size="sm" variant="plain" aria-label={`${visible ? c.remove : c.restore}: ${title}`} onClick={() => setChosen(post)}>
                      {visible ? c.remove : c.restore}
                    </Button>
                  </td>
                </tr>
              );
            })}
          </Table>
          <Pager page={page} pages={Math.max(1, Math.ceil(data.total / pageSize))} onPage={setPage} total={t.totalPosts(data.total, format.number(data.total))} />
        </>
      )}
      {chosen && <ModerateDialog content={chosen} onClose={() => setChosen(null)} onSaved={reload} />}
    </>
  );
}
