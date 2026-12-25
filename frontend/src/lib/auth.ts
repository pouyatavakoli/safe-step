import "server-only";
import { cookies } from "next/headers";
import { redirect } from "next/navigation";
import { cache } from "react";
import { loginPath } from "./access";
import { readApi } from "./serverApi";
import type { Me } from "./types";

/** The current user, read from the API once for each page request. Null means guest. */
export const getMe = cache(async (): Promise<Me | null> => ((await cookies()).has("session") ? readApi<Me>("/me") : null));

/** Sends guests to login, and back to `path` afterwards. */
export async function requireUser(path: string): Promise<Me> {
  return (await getMe()) ?? redirect(loginPath(path));
}
