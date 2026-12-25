import type { Metadata } from "next";
import { notFound } from "next/navigation";
import { Result } from "@/features/cats/Result";
import { catMessages } from "@/features/cats/messages";
import { requireUser } from "@/lib/auth";
import { getLocale } from "@/lib/i18n/server";

export async function generateMetadata(): Promise<Metadata> {
  return { title: catMessages[await getLocale()].justGive };
}

export default async function ResultPage({ params }: PageProps<"/cats/result/[id]">) {
  const { id } = await params;
  if (!/^\d{1,15}$/.test(id)) notFound();
  await requireUser(`/cats/result/${id}`);
  return <Result id={id} />;
}
