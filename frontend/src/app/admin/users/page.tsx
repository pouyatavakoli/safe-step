import type { Metadata } from "next";
import { Users } from "@/features/admin/Users";
import { moderationMessages } from "@/features/admin/moderationMessages";
import { getLocale } from "@/lib/i18n/server";

export async function generateMetadata(): Promise<Metadata> {
  return { title: moderationMessages[await getLocale()].users };
}

export default function UsersPage() {
  return <Users />;
}
