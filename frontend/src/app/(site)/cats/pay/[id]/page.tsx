import type { Metadata } from "next";
import { notFound } from "next/navigation";
import { LoginNeeded } from "@/components/AskLogin";
import { TestPayment } from "@/features/cats/TestPayment";
import { catMessages } from "@/features/cats/messages";
import { getMe } from "@/lib/auth";
import { getLocale } from "@/lib/i18n/server";

export async function generateMetadata(): Promise<Metadata> {
  return { title: catMessages[await getLocale()].test };
}

/** Stands in for the page of a payment provider, so it opens only for test payments. */
export default async function PayPage({ params }: PageProps<"/cats/pay/[id]">) {
  const { id } = await params;
  if ((process.env.SAMPLE_API !== "1" && process.env.PAYMENTS !== "test") || !/^\d{1,15}$/.test(id)) notFound();
  if (!(await getMe())) return <LoginNeeded />;
  return <TestPayment id={id} />;
}
