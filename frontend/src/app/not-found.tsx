import type { Metadata } from "next";
import { aboutMessages } from "@/features/info/aboutMessages";
import { Lost } from "@/features/info/Lost";
import { getLocale } from "@/lib/i18n/server";
import SiteLayout from "./(site)/layout";

export async function generateMetadata(): Promise<Metadata> {
  return { title: aboutMessages[await getLocale()].notFound };
}

/** For addresses that belong to no part of the site. The page beside it, in `(site)`, already has the frame. */
export default async function NotFound() {
  return (
    <SiteLayout>
      <Lost locale={await getLocale()} />
    </SiteLayout>
  );
}
