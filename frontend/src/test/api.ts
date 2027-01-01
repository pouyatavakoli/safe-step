import { vi } from "vitest";
import { handleSample } from "@/sample/handler";
import type { Me } from "@/lib/types";
import { samplePassword } from "@/sample/data";

/** Connects `fetch` to a fresh sample API, logged in as `name` when given. */
export function connectSampleApi(name?: string) {
  const store = crypto.randomUUID();
  let session: string | undefined;
  const call = (method: string, path: string, body?: Record<string, unknown>, file?: Uint8Array<ArrayBuffer>) => {
    const url = new URL(path, "http://localhost");
    const answer = handleSample({ store, session, method, path: url.pathname.replace(/^\/api/, ""), query: url.searchParams, body, file });
    if (answer.session !== undefined) session = answer.session?.id;
    return answer;
  };
  if (name) call("POST", "/api/auth/login", { email: `${name}@example.test`, password: samplePassword });
  const fetch = vi.fn(async (path: string, init?: RequestInit) => {
    const upload = init?.body instanceof Blob ? new Uint8Array(await init.body.arrayBuffer()) : undefined;
    const { status, body } = call(init?.method ?? "GET", path, init?.body && !upload ? JSON.parse(init.body as string) : undefined, upload);
    return new Response(body === undefined ? null : JSON.stringify(body), { status });
  });
  vi.stubGlobal("fetch", fetch);
  return { call, fetch };
}

/** The same, together with the account as the pages see it. */
export function signIn(name: string) {
  const api = connectSampleApi(name);
  return { ...api, me: api.call("GET", "/api/me").body as Me };
}
