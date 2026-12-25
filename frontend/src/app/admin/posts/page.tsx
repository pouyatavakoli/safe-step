import type { Metadata } from "next";
import { PostsAdmin } from "@/features/admin/PostsAdmin";
import { moderationMessages } from "@/features/admin/moderationMessages";
import { getLocale } from "@/lib/i18n/server";

export async function generateMetadata(): Promise<Metadata> {
  return { title: moderationMessages[await getLocale()].allPosts };
}

export default function PostsAdminPage() {
  return <PostsAdmin />;
}
