import { redirect } from "next/navigation";
import { cityPath, firstCity, placePath } from "@/features/cities/cities";
import { getCity } from "@/features/cities/server";

/** Opens the city that the visitor saw last. Links from before there were several cities name only a place, and all of those are in Tehran. */
export default async function HomePage({ searchParams }: PageProps<"/">) {
  const { place } = await searchParams;
  redirect(typeof place === "string" ? placePath({ city_slug: firstCity, neighborhood_slug: encodeURIComponent(place) }) : cityPath(await getCity()));
}
