"use client";

import { LanguageIcon } from "@heroicons/react/24/outline";
import { useRouter } from "next/navigation";
import { localeCookie, locales, type Locale } from "@/lib/i18n";
import { useLocale } from "@/lib/i18n/client";

export function LanguageButton({ className = "" }: { className?: string }) {
  const router = useRouter();
  const names = Object.keys(locales) as Locale[];
  const next = names[(names.indexOf(useLocale()) + 1) % names.length]!;

  function change() {
    document.cookie = `${localeCookie}=${next}; path=/; max-age=31536000; samesite=lax`;
    router.refresh();
  }

  return (
    <button type="button" lang={next} onClick={change} className={`flex min-h-11 items-center gap-2 rounded-lg px-3 font-semibold hover:bg-wash ${className}`}>
      <LanguageIcon className="size-5" />
      {locales[next].name}
    </button>
  );
}
