import type { Metadata } from "next";
import { Suspense } from "react";
import { Loading } from "@/components/Status";
import { Shop } from "@/features/cats/Shop";
import { catMessages } from "@/features/cats/messages";
import { getLocale } from "@/lib/i18n/server";

export async function generateMetadata(): Promise<Metadata> {
  return { title: catMessages[await getLocale()].title };
}

export default function CatsPage() {
  return (
    <Suspense fallback={<main id="main" className="page"><Loading /></main>}>
      <Shop />
    </Suspense>
  );
}
