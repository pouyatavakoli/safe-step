import "server-only";
import { cookies } from "next/headers";
import { redirect } from "next/navigation";
import { cache } from "react";
import { handleSample } from "@/sample/handler";
import { loginPath } from "./access";
import type { Me } from "./types";

/** The current user, read from the API once for each page request. Null means guest. */
export const getMe = cache(async (): Promise<Me | null> => {
  const jar = await cookies();
  const session = jar.get("session")?.value;
  if (!session) return null;

  if (process.env.SAMPLE_API === "1") {
    const answer = handleSample({ method: "GET", path: "/me", session, store: jar.get("sample_store")?.value });
    return answer.status === 200 ? (answer.body as Me) : null;
  }
  try {
    const response = await fetch(`${process.env.API_URL || "http://127.0.0.1:8080"}/api/me`, {
      headers: { Cookie: `session=${encodeURIComponent(session)}` },
      cache: "no-store",
    });
    return response.ok ? ((await response.json()) as Me) : null;
  } catch {
    return null;
  }
});

/** Sends guests to login, and back to `path` afterwards. */
export async function requireUser(path: string): Promise<Me> {
  return (await getMe()) ?? redirect(loginPath(path));
}
