"use client";

import { Avatar } from "@/components/Avatar";
import { EmptyState } from "@/components/EmptyState";
import { StatList } from "@/components/Stats";
import { Loading, LoadError } from "@/components/Status";
import { Posts } from "@/features/content/PostList";
import { ApiError } from "@/lib/api";
import { useFormat, useMessages } from "@/lib/i18n/client";
import type { Content, PublicUser } from "@/lib/types";
import { useApi } from "@/lib/useApi";
import { usePages } from "@/lib/usePages";
import { accountMessages } from "./messages";

/** What everyone can see about a person. */
export function Profile({ id }: { id: string }) {
  const t = useMessages(accountMessages);
  const format = useFormat();
  const { data: user, error, reload } = useApi<PublicUser>(`/users/${id}`);
  const posts = usePages<Content>(`/users/${id}/contents?`);

  if (error instanceof ApiError && error.code === "not_found") return <EmptyState title={t.noUser} />;
  if (error) return <LoadError error={error} retry={reload} />;
  if (!user) return <Loading />;
  return (
    <>
      <header className="flex flex-wrap items-center gap-5">
        <Avatar name={user.display_name} large />
        <div className="min-w-0">
          <h1 className="text-3xl [overflow-wrap:anywhere]">{user.display_name}</h1>
          <p className="text-muted">{t.since(format.date(user.created_at))}</p>
        </div>
      </header>
      {user.bio && (
        <p dir="auto" className="mt-4 max-w-[62ch] whitespace-pre-line [overflow-wrap:anywhere]">
          {user.bio}
        </p>
      )}
      <div className="my-6">
        <StatList
          items={[
            [t.karma, format.number(user.post_karma + user.comment_karma)],
            [t.posts, format.number(user.contribution_count)],
          ]}
        />
      </div>
      <section aria-label={t.posts} className="card py-1">
        <Posts pages={posts} empty={t.profileEmpty} withPlace />
      </section>
    </>
  );
}
