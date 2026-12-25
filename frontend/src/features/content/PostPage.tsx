"use client";

import Link from "next/link";
import { BackButton } from "@/components/BackButton";
import { ButtonLink } from "@/components/Button";
import { EmptyState } from "@/components/EmptyState";
import { Steps, type Step } from "@/components/Steps";
import { Loading, LoadError } from "@/components/Status";
import { placePath } from "@/features/cities/cities";
import { usePlaceName } from "@/features/map/usePlaceName";
import { ApiError } from "@/lib/api";
import { useMessages } from "@/lib/i18n/client";
import type { Content, PostNeighbor, PostNeighbors } from "@/lib/types";
import { useApi } from "@/lib/useApi";
import { contentMessages } from "./messages";
import { PostCard } from "./PostCard";

/** One post on its own page, so people can share it. */
export function PostPage({ id }: { id: string }) {
  const t = useMessages(contentMessages);
  const nameOf = usePlaceName();
  const { data: post, error, reload, setData } = useApi<Content>(`/contents/${encodeURIComponent(id)}`);
  // Without these the post still works, so a failure here stays quiet.
  const { data: around } = useApi<PostNeighbors>(`/contents/${encodeURIComponent(id)}/neighbors`);
  const step = (to: PostNeighbor | null | undefined): Step | null => (to ? { name: to.title || t.kinds[to.kind], href: `/posts/${to.id}` } : null);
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
      <div className="mb-2 flex items-center justify-between gap-3">
        <BackButton to={placePath(post)} className="" />
        <Steps previous={step(around?.previous)} next={step(around?.next)} />
      </div>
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
