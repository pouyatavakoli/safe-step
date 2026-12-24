import type { Metadata } from "next";
import { shared } from "@/components/messages";
import { EmailStatus } from "@/features/auth/EmailStatus";
import { requireUser } from "@/lib/auth";
import { getLocale } from "@/lib/i18n/server";

export async function generateMetadata(): Promise<Metadata> {
  return { title: shared[await getLocale()].account };
}

export default async function AccountPage() {
  const me = await requireUser("/account");
  return (
    <main id="main" className="page">
      <h1 className="text-3xl">{me.display_name}</h1>
      <p className="text-muted">{me.email}</p>
      <EmailStatus />
    </main>
  );
}
