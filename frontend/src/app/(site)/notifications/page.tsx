import type { Metadata } from "next";
import { LoginNeeded } from "@/components/AskLogin";
import { Notifications } from "@/features/notifications/Notifications";
import { notificationMessages } from "@/features/notifications/messages";
import { getMe } from "@/lib/auth";
import { getLocale } from "@/lib/i18n/server";

export async function generateMetadata(): Promise<Metadata> {
  return { title: notificationMessages[await getLocale()].title };
}

export default async function NotificationsPage() {
  if (!(await getMe())) return <LoginNeeded />;
  return <Notifications />;
}
