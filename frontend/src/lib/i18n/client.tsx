"use client";

import { createContext, useContext, useMemo, type ReactNode } from "react";
import { createFormat, defaultLocale, type Locale, type Messages } from ".";

const LocaleContext = createContext<Locale>(defaultLocale);

export function LocaleProvider({ locale, children }: { locale: Locale; children: ReactNode }) {
  return <LocaleContext value={locale}>{children}</LocaleContext>;
}

export const useLocale = () => useContext(LocaleContext);

export function useMessages<T>(messages: Messages<T>): T {
  return messages[useLocale()];
}

export function useFormat() {
  const locale = useLocale();
  return useMemo(() => createFormat(locale), [locale]);
}
