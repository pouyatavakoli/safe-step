import type { Metadata } from "next";
import { Notifications } from "@/features/notifications/Notifications";
import { notificationMessages } from "@/features/notifications/messages";
import { requireUser } from "@/lib/auth";
import { getLocale } from "@/lib/i18n/server";

export async function generateMetadata(): Promise<Metadata> {
  return { title: notificationMessages[await getLocale()].title };
}

export default async function NotificationsPage() {
  await requireUser("/notifications");
  return <Notifications />;
}
