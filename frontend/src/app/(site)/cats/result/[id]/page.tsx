import type { Metadata } from "next";
import { notFound } from "next/navigation";
import { LoginNeeded } from "@/components/AskLogin";
import { Result } from "@/features/cats/Result";
import { catMessages } from "@/features/cats/messages";
import { getMe } from "@/lib/auth";
import { getLocale } from "@/lib/i18n/server";

export async function generateMetadata(): Promise<Metadata> {
  return { title: catMessages[await getLocale()].justGive };
}

export default async function ResultPage({ params }: PageProps<"/cats/result/[id]">) {
  const { id } = await params;
  if (!/^\d{1,15}$/.test(id)) notFound();
  if (!(await getMe())) return <LoginNeeded />;
  return <Result id={id} />;
}
