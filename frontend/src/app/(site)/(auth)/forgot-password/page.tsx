import type { Metadata } from "next";
import { EmailLinkForm } from "@/features/auth/EmailLinkForm";
import { authMessages } from "@/features/auth/messages";
import { getLocale } from "@/lib/i18n/server";

export async function generateMetadata(): Promise<Metadata> {
  return { title: authMessages[await getLocale()].forgotTitle };
}

export default async function ForgotPasswordPage() {
  const t = authMessages[await getLocale()];
  return (
    <div className="grid gap-5">
      <div>
        <h1 className="text-3xl">{t.forgotTitle}</h1>
        <p className="mt-1 text-muted">{t.forgotLead}</p>
      </div>
      <EmailLinkForm kind="password/forgot" />
    </div>
  );
}
