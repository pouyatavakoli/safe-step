import type { Metadata } from "next";
import { redirect } from "next/navigation";
import { LoginForm } from "@/features/auth/LoginForm";
import { authMessages } from "@/features/auth/messages";
import { safeNext } from "@/features/auth/rules";
import { getMe } from "@/lib/auth";
import { getLocale } from "@/lib/i18n/server";

export async function generateMetadata(): Promise<Metadata> {
  return { title: authMessages[await getLocale()].login };
}

export default async function LoginPage({ searchParams }: { searchParams: Promise<{ next?: string | string[] }> }) {
  const { next } = await searchParams;
  const target = safeNext([next].flat()[0]);
  if (await getMe()) redirect(target);
  return <LoginForm next={target} />;
}
