import type { Metadata } from "next";
import { Give } from "@/features/cats/Give";
import { catMessages } from "@/features/cats/messages";
import { getLocale } from "@/lib/i18n/server";

export async function generateMetadata(): Promise<Metadata> {
  return { title: catMessages[await getLocale()].give };
}

export default function GivePage() {
  return <Give />;
}
