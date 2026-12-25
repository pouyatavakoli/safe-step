import type { Metadata } from "next";
import { ResetForm } from "@/features/auth/ResetForm";
import { authMessages } from "@/features/auth/messages";
import { getLocale } from "@/lib/i18n/server";

export async function generateMetadata(): Promise<Metadata> {
  return { title: authMessages[await getLocale()].resetTitle, robots: { index: false } };
}

export default async function ResetPasswordPage({ searchParams }: { searchParams: Promise<{ token?: string | string[] }> }) {
  const { token } = await searchParams;
  return <ResetForm token={[token].flat()[0] ?? ""} />;
}
