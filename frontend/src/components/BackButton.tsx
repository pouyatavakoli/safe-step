"use client";

import { ArrowLeftIcon } from "@heroicons/react/24/outline";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { useMessages } from "@/lib/i18n/client";
import { canGoBack } from "@/lib/trail";
import { shared } from "./messages";

/** Goes to the last page of the site, with its search and its place on the page. People from outside go to the page above this one. */
export function BackButton({ to, className = "mb-2" }: { to: string; className?: string }) {
  const t = useMessages(shared);
  const router = useRouter();
  return (
    <div className={className}>
      <Link
        href={to}
        onClick={(event) => {
          if (event.metaKey || event.ctrlKey || event.shiftKey || !canGoBack()) return;
          event.preventDefault();
          router.back();
        }}
        className="-ms-2 inline-flex min-h-11 items-center gap-2 rounded-lg px-2 font-semibold text-muted hover:bg-line/60 hover:text-ink"
      >
        <ArrowLeftIcon className="size-5 rtl:-scale-x-100" />
        {t.back}
      </Link>
    </div>
  );
}
