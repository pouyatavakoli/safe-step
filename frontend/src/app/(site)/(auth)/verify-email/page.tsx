import type { Metadata } from "next";
import { VerifyForm } from "@/features/auth/VerifyForm";
import { authMessages } from "@/features/auth/messages";
import { getLocale } from "@/lib/i18n/server";

export async function generateMetadata(): Promise<Metadata> {
  return { title: authMessages[await getLocale()].verifyTitle, robots: { index: false } };
}

export default async function VerifyEmailPage({ searchParams }: { searchParams: Promise<{ token?: string | string[] }> }) {
  const { token } = await searchParams;
  return <VerifyForm token={[token].flat()[0] ?? ""} />;
}
