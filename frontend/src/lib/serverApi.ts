import "server-only";
import { cookies } from "next/headers";
import { handleSample } from "@/sample/handler";

/** Reads one answer of the API while the server builds a page. Null when there is none. */
export async function readApi<T>(path: string): Promise<T | null> {
  const jar = await cookies();
  const session = jar.get("session")?.value;
  if (process.env.SAMPLE_API === "1") {
    const answer = handleSample({ method: "GET", path, session, store: jar.get("sample_store")?.value });
    return answer.status === 200 ? (answer.body as T) : null;
  }
  try {
    const response = await fetch(`${process.env.API_URL || "http://127.0.0.1:8080"}/api${path}`, {
      headers: session ? { Cookie: `session=${encodeURIComponent(session)}` } : {},
      cache: "no-store",
    });
    return response.ok ? ((await response.json()) as T) : null;
  } catch {
    return null;
  }
}
