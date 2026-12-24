"use client";

import { useCallback } from "react";
import { useLocale } from "@/lib/i18n/client";
import type { Locale } from "@/lib/i18n";

/** The API stores one name for each city. These are the names in the other languages. */
const names: Partial<Record<Locale, Record<string, string>>> = {
  fa: { tehran: "تهران", isfahan: "اصفهان", shiraz: "شیراز", tabriz: "تبریز", yazd: "یزد" },
};

export function useCityName() {
  const locale = useLocale();
  return useCallback(({ slug, name }: { slug: string; name: string }) => names[locale]?.[slug] ?? name, [locale]);
}
