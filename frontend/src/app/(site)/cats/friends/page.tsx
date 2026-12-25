import type { Metadata } from "next";
import { Friends } from "@/features/cats/Friends";
import { careMessages } from "@/features/cats/careMessages";
import { getLocale } from "@/lib/i18n/server";

export async function generateMetadata(): Promise<Metadata> {
  return { title: careMessages[await getLocale()].friends };
}

export default function FriendsPage() {
  return <Friends />;
}
