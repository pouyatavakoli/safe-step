import "server-only";
import { cookies } from "next/headers";
import { cityCookie, firstCity, hasMap } from "./cities";

/** The city whose map this visitor saw last. */
export async function getCity(): Promise<string> {
  const last = (await cookies()).get(cityCookie)?.value;
  return last && hasMap(last) ? last : firstCity;
}
