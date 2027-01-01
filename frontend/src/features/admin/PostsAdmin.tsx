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
import { AspectChips } from "@/features/reviews/AspectChips";
import { useAspectName, useAspects } from "@/features/reviews/useAspects";
import { can } from "@/lib/access";
import { useFormat, useMessages } from "@/lib/i18n/client";
import { useSession } from "@/lib/session";
import type { City, Content } from "@/lib/types";
import { useApi } from "@/lib/useApi";
import { useDelayed } from "@/lib/useDelayed";
import { useFilter } from "@/lib/useFilter";
import { usePage } from "@/lib/usePage";
import { AdminPage } from "./AdminShell";
import { moderationMessages } from "./moderationMessages";
import { SmallImages } from "./SmallImages";
import { useReviewName } from "./useReviewName";

export function PostsAdmin() {
  const t = useMessages(moderationMessages);
  const allowed = can(useSession(), "content.moderate");
  return (
    <AdminPage title={t.allPosts} needs="content.moderate">
      {allowed && <AllPosts />}
    </AdminPage>
  );
}

/** Every review and reply in the cities of this admin, the newest first. */
function AllPosts() {
  const t = useMessages(moderationMessages);
  const c = useMessages(contentMessages);
  const format = useFormat();
  const me = useSession();
  const cityName = useCityName();
  const nameOf = useFullPlaceName();
  const titleOf = useReviewName();
  const aspectName = useAspectName();
  const [query, setQuery] = useFilter("q", "");
  const [kind, setKind] = useFilter("kind", "");
  const [status, setStatus] = useFilter("status", "");
  const [city, setCity] = useFilter("city", "");
  const [aspect, setAspect] = useFilter("aspect", "");
  const [chosen, setChosen] = useState<Content | null>(null);
  const search = useDelayed(query.trim());
  const cities = useApi<City[]>("/cities").data?.filter((one) => one.total_count > 0 && can(me, "content.moderate", one.slug)) ?? [];
  const { aspects = [] } = useAspects();
  const { items, total, error, reload, page, pages, setPage, turning } = usePage<Content>(`/admin/contents?${new URLSearchParams({ query: search, kind, status, city, aspect })}`);

  return (
    <>
      <div className="mb-4 grid gap-2.5 min-[360px]:grid-cols-2 sm:flex sm:flex-wrap">
        <SearchField label={t.searchPosts} value={query} onChange={setQuery} className="w-full min-[360px]:max-sm:col-span-2 sm:max-w-80" />
        <Select aria-label={t.kindLabel} value={kind} onChange={(event) => setKind(event.target.value)}>
          <option value="">{t.everyKind}</option>
          <option value="review">{t.post}</option>
          <option value="comment">{t.reply}</option>
        </Select>
        <Select aria-label={t.aspect} value={aspect} onChange={(event) => setAspect(event.target.value)}>
          <option value="">{t.everyAspect}</option>
          {aspects.map((one) => (
            <option key={one.key} value={one.key}>
              {aspectName(one)}
            </option>
          ))}
        </Select>
        <Select aria-label={t.status} value={status} onChange={(event) => setStatus(event.target.value)} className={cities.length > 1 ? "" : "min-[360px]:max-sm:col-span-2"}>
          <option value="">{t.everyStatus}</option>
          <option value="visible">{t.visible}</option>
          <option value="removed">{t.hiddenPost}</option>
        </Select>
        {cities.length > 1 && (
          <Select aria-label={t.place} value={city} onChange={(event) => setCity(event.target.value)}>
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
      ) : !items ? (
        <Loading />
      ) : !items.length ? (
        <div className="card">
          <EmptyState title={t.noPosts} />
        </div>
      ) : (
        <div aria-busy={turning} className={turning ? "opacity-60" : ""}>
          <Table
            label={t.allPosts}
            head={
              <>
                {[t.post, t.writer, t.place, t.date, t.votes, t.status].map((label) => (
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
            {items.map((post) => {
              const title = titleOf(post);
              const visible = post.status === "visible";
              return (
                <tr key={post.id}>
                  <th scope="row" className="[.data-table:not(.is-cards)_&]:min-w-56 [.data-table:not(.is-cards)_&]:max-w-96">
                    <span className="block text-[13px] font-normal text-muted">{post.kind === "comment" ? t.reply : t.post}</span>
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
                    {/* Without words, the stars are already in the line above. */}
                    {(post.title || post.body) && <AspectChips aspects={post.aspects} />}
                    <SmallImages images={post.images} />
                  </th>
                  <td data-label={t.writer}>
                    {post.author ? (
                      <Link href={`/users/${post.author.id}`} className="link inline-flex min-h-6 items-center">
                        <bdi>{post.author.display_name}</bdi>
                      </Link>
                    ) : post.anonymous ? (
                      c.unnamed
                    ) : (
                      c.formerMember
                    )}
                  </td>
                  <td data-label={t.place}>{nameOf(post)}</td>
                  <td data-label={t.date}>{format.date(post.created_at)}</td>
                  <td data-label={t.votes}>{format.number(post.score)}</td>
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
          <Pager page={page} pages={pages} onPage={setPage} total={t.totalPosts(total, format.number(total))} />
        </div>
      )}
      {chosen && <ModerateDialog content={chosen} onClose={() => setChosen(null)} onSaved={reload} />}
    </>
  );
}
