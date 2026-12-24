import type { Metadata } from "next";
import { notFound } from "next/navigation";
import { contentMessages } from "@/features/content/messages";
import { PostPage } from "@/features/content/PostPage";
import { getLocale } from "@/lib/i18n/server";

export async function generateMetadata(): Promise<Metadata> {
  return { title: contentMessages[await getLocale()].kinds.post };
}

export default async function Page({ params }: { params: Promise<{ id: string }> }) {
  const { id } = await params;
  if (!/^\d{1,15}$/.test(id)) notFound();
  return (
    <main id="main" className="page max-w-[760px]">
      <PostPage id={id} />
    </main>
  );
}
