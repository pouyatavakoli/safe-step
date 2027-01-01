import type { Metadata } from "next";
import { notFound } from "next/navigation";
import { contentMessages } from "@/features/content/messages";
import { PostPage } from "@/features/content/PostPage";
import { shared } from "@/components/messages";
import { cityName, hasMap, hasPlace, placeName } from "@/features/cities/cities";
import { readApi } from "@/lib/serverApi";
import { sharePicture } from "@/lib/share";
import type { Content } from "@/lib/types";
import { getLocale } from "@/lib/i18n/server";

export async function generateMetadata({ params }: PageProps<"/posts/[id]">): Promise<Metadata> {
  const [{ id }, locale] = [await params, await getLocale()];
  const t = contentMessages[locale];
  const post = /^\d{1,15}$/.test(id) ? await readApi<Content>(`/contents/${id}`) : null;
  if (post?.status !== "visible" || (hasMap(post.city_slug) && !hasPlace(post))) return { title: t.kinds.post };
  const city = cityName(post.city_slug, locale);
  return {
    title: post.title || t.postIn(placeName(post, locale)),
    description: post.body ? cut(post.body, 160) : undefined,
    ...sharePicture(post.city_slug, locale, shared[locale].home(city)),
  };
}

/** Whole words, up to `most` letters. */
const cut = (text: string, most: number) => (text.length <= most ? text : `${text.slice(0, most).replace(/\s+\S*$/, "")}…`);

export default async function Page({ params }: { params: Promise<{ id: string }> }) {
  const { id } = await params;
  if (!/^\d{1,15}$/.test(id)) notFound();
  return (
    <main id="main" className="page max-w-[760px]">
      <PostPage id={id} />
    </main>
  );
}
