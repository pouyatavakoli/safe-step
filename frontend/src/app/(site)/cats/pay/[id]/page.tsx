import type { Metadata } from "next";
import { notFound } from "next/navigation";
import { TestPayment } from "@/features/cats/TestPayment";
import { catMessages } from "@/features/cats/messages";
import { requireUser } from "@/lib/auth";
import { getLocale } from "@/lib/i18n/server";

export async function generateMetadata(): Promise<Metadata> {
  return { title: catMessages[await getLocale()].test };
}

/** The Go server sends people to the real payment provider instead. */
export default async function PayPage({ params }: PageProps<"/cats/pay/[id]">) {
  const { id } = await params;
  if (process.env.SAMPLE_API !== "1" || !/^\d{1,15}$/.test(id)) notFound();
  await requireUser(`/cats/pay/${id}`);
  return <TestPayment id={id} />;
}
