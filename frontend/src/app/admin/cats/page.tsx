import type { Metadata } from "next";
import { CatsAdmin } from "@/features/admin/CatsAdmin";
import { careMessages } from "@/features/cats/careMessages";
import { getLocale } from "@/lib/i18n/server";

export async function generateMetadata(): Promise<Metadata> {
  return { title: careMessages[await getLocale()].admin };
}

export default function CatsAdminPage() {
  return <CatsAdmin />;
}
