import { NextResponse, type NextRequest } from "next/server";
import { cityCookie, cityPath, firstCity, isCitySlug, placePath } from "@/features/cities/cities";

/**
 * Opens the city that the visitor saw last. This answers before any page is sent, so nobody sees one page and then another.
 * Links from before there were several cities name only a place, and all of those are in Tehran.
 */
export function proxy({ cookies, nextUrl }: NextRequest) {
  const place = nextUrl.searchParams.get("place");
  const last = cookies.get(cityCookie)?.value;
  const path = place ? placePath({ city_slug: firstCity, neighborhood_slug: encodeURIComponent(place) }) : cityPath(last && isCitySlug(last) ? last : firstCity);
  return NextResponse.redirect(new URL(path, nextUrl), 307);
}

export const config = { matcher: "/" };
