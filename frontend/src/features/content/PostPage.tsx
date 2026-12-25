"use client";

import Link from "next/link";
import { ButtonLink } from "@/components/Button";
import { EmptyState } from "@/components/EmptyState";
import { Loading, LoadError } from "@/components/Status";
import { placePath } from "@/features/cities/cities";
import { usePlaceName } from "@/features/map/usePlaceName";
import { ApiError } from "@/lib/api";
import { useMessages } from "@/lib/i18n/client";
import type { Content } from "@/lib/types";
import { useApi } from "@/lib/useApi";
import { contentMessages } from "./messages";
import { PostCard } from "./PostCard";

/** One post on its own page, so people can share it. */
export function PostPage({ id }: { id: string }) {
  const t = useMessages(contentMessages);
  const nameOf = usePlaceName();
  const { data: post, error, reload, setData } = useApi<Content>(`/contents/${encodeURIComponent(id)}`);
  if (error instanceof ApiError && error.code === "not_found")
    return (
      <EmptyState title={t.gone}>
        <ButtonLink href="/">{t.toMap}</ButtonLink>
      </EmptyState>
    );
  if (error) return <LoadError error={error} retry={reload} />;
  if (!post) return <Loading />;
  const place = nameOf(post);
  return (
    <>
      <h1 className="text-2xl">{t.postIn(place)}</h1>
      <Link href={placePath(post)} className="link inline-flex min-h-11 items-center">
        {t.seePlace(place)}
      </Link>
      <div className="card mt-2 py-1 [&>article]:border-0">
        <PostCard content={post} onChange={setData} expanded />
      </div>
    </>
  );
}
