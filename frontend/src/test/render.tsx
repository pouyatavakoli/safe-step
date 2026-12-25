import { render } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import type { ReactNode } from "react";
import { AskLoginProvider } from "@/components/AskLogin";
import { ToastProvider } from "@/components/Toast";
import type { Locale } from "@/lib/i18n";
import { LocaleProvider } from "@/lib/i18n/client";
import { SessionProvider } from "@/lib/session";
import type { Me, PermissionKey } from "@/lib/types";

export const person = (changes: Partial<Me> = {}): Me => ({
  id: 3,
  display_name: "Neda",
  bio: "",
  post_karma: 48,
  comment_karma: 16,
  contribution_count: 4,
  created_at: "2026-09-02T09:00:00Z",
  email: "neda@example.test",
  is_verified: true,
  role: "user",
  permissions: [],
  trust_score: 1.9,
  ban: null,
  cities: [],
  application: null,
  karma_to_apply: 100,
  unread_count: 0,
  ...changes,
});

export const adminWith = (...keys: PermissionKey[]) =>
  person({ id: 2, display_name: "Arash", role: "admin", permissions: keys.map((key, id) => ({ id, key, city_id: null, city_slug: null })) });

/** Renders with the providers that every page has. */
export function show(ui: ReactNode, { me = null, locale = "en" }: { me?: Me | null; locale?: Locale } = {}) {
  const wrap = (node: ReactNode) => (
    <LocaleProvider locale={locale}>
      <SessionProvider me={me}>
        <ToastProvider>
          <AskLoginProvider>{node}</AskLoginProvider>
        </ToastProvider>
      </SessionProvider>
    </LocaleProvider>
  );
  return { user: userEvent.setup(), ...render(wrap(ui)) };
}
