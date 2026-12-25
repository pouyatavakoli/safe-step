import "server-only";
import { cookies, headers } from "next/headers";
import { localeCookie, pickLocale } from ".";

export async function getLocale() {
  return pickLocale((await cookies()).get(localeCookie)?.value, (await headers()).get("accept-language"));
}
