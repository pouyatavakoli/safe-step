import type { Metadata } from "next";
import type { ReactNode } from "react";
import { LoginNeeded } from "@/components/AskLogin";
import { ButtonLink } from "@/components/Button";
import { EmptyState } from "@/components/EmptyState";
import { SiteHeader } from "@/components/SiteHeader";
import { AdminShell } from "@/features/admin/AdminShell";
import { adminMessages } from "@/features/admin/messages";
import { isAdmin } from "@/lib/access";
import { getMe } from "@/lib/auth";
import { getLocale } from "@/lib/i18n/server";

export async function generateMetadata(): Promise<Metadata> {
  // A title in a layout replaces the template above it, so the pages below need it again.
  return { title: { default: `${adminMessages[await getLocale()].area} · SafeStep`, template: "%s · SafeStep" }, robots: { index: false } };
}

export default async function AdminLayout({ children }: { children: ReactNode }) {
  const me = await getMe();
  if (!me)
    return (
      <>
        <SiteHeader />
        <LoginNeeded />
      </>
    );
  if (isAdmin(me)) return <AdminShell>{children}</AdminShell>;

  const t = adminMessages[await getLocale()];
  return (
    <>
      <SiteHeader />
      <main id="main" className="page">
        <h1 className="sr-only">{t.noAccess}</h1>
        <EmptyState title={t.noAccess}>
          <p>{t.noAccessLead}</p>
          <ButtonLink href="/">{t.toMap}</ButtonLink>
        </EmptyState>
      </main>
    </>
  );
}
