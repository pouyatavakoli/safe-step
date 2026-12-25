import type { Metadata } from "next";
import type { Locale } from "./i18n";

/** What a shared link shows: a picture of the city's map, with the title and sentence of the page. */
export function sharePicture(city: string, locale: Locale, alt: string): Pick<Metadata, "openGraph" | "twitter"> {
  const images = [{ url: `/share/${city}-${locale}.jpg`, width: 1200, height: 630, alt }];
  return { openGraph: { type: "website", siteName: "SafeStep", locale, images }, twitter: { card: "summary_large_image", images } };
}
