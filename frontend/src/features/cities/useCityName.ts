"use client";

import { useCallback } from "react";
import { useLocale } from "@/lib/i18n/client";
import { cityName } from "./cities";

export function useCityName() {
  const locale = useLocale();
  return useCallback(({ slug, name }: { slug: string; name?: string }) => cityName(slug, locale, name), [locale]);
}
