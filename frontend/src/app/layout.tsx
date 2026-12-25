import "@fontsource/lalezar";
import "@fontsource-variable/vazirmatn";
import "./globals.css";
import type { Metadata, Viewport } from "next";
import type { ReactNode } from "react";
import { AskLoginProvider } from "@/components/AskLogin";
import { shared } from "@/components/messages";
import { ToastProvider } from "@/components/Toast";
import { Trail } from "@/components/Trail";
import { Pwa } from "@/features/pwa/Pwa";
import { getMe } from "@/lib/auth";
import { cityName, firstCity } from "@/features/cities/cities";
import { sharePicture } from "@/lib/share";
import { locales } from "@/lib/i18n";
import { LocaleProvider } from "@/lib/i18n/client";
import { getLocale } from "@/lib/i18n/server";
import { SessionProvider } from "@/lib/session";

export async function generateMetadata(): Promise<Metadata> {
  const locale = await getLocale();
  return {
    // Pictures of shared links need a full address. It is a setting, because the address in a request can be forged.
    metadataBase: new URL(process.env.SITE_URL || "http://localhost:3000"),
    title: { default: "SafeStep", template: "%s · SafeStep" },
    description: shared[locale].description,
    ...sharePicture(firstCity, locale, shared[locale].home(cityName(firstCity, locale))),
  };
}

export const viewport: Viewport = { themeColor: "#ffffff", viewportFit: "cover" };

export default async function RootLayout({ children }: { children: ReactNode }) {
  const [locale, me] = await Promise.all([getLocale(), getMe()]);
  return (
    <html lang={locale} dir={locales[locale].dir}>
      <body className="font-sans">
        <LocaleProvider locale={locale}>
          <SessionProvider me={me}>
            <ToastProvider>
              <AskLoginProvider>
                <Trail />
                <Pwa />
                <a href="#main" className="sr-only z-50 rounded-lg bg-ink px-4 py-2 text-white focus:not-sr-only focus:fixed focus:start-3 focus:top-3">
                  {shared[locale].skip}
                </a>
                {children}
              </AskLoginProvider>
            </ToastProvider>
          </SessionProvider>
        </LocaleProvider>
      </body>
    </html>
  );
}
