import { afterEach, beforeEach, expect, test, vi } from "vitest";
import { readApi } from "./serverApi";

const jar = new Map<string, string>();
vi.mock("next/headers", () => ({ cookies: async () => ({ get: (name: string) => (jar.has(name) ? { name, value: jar.get(name)! } : undefined) }) }));

const fetch = vi.fn<typeof globalThis.fetch>();
beforeEach(() => {
  jar.clear();
  fetch.mockReset();
  vi.stubGlobal("fetch", fetch);
  vi.stubEnv("SAMPLE_API", "");
  vi.stubEnv("API_URL", "http://api.example.test");
});
afterEach(() => {
  vi.unstubAllEnvs();
  vi.unstubAllGlobals();
});

test("reads the real API with the session and never keeps the answer", async () => {
  jar.set("session", "a;b");
  jar.set("other", "private");
  fetch.mockResolvedValue(Response.json({ id: 1 }));
  expect(await readApi("/me")).toEqual({ id: 1 });
  expect(fetch).toHaveBeenCalledWith("http://api.example.test/api/me", { headers: { Cookie: "session=a%3Bb" }, cache: "no-store" });
});

test("sends no cookie for a guest, and uses the local API without a setting", async () => {
  vi.stubEnv("API_URL", "");
  fetch.mockResolvedValue(Response.json([]));
  await readApi("/cities");
  expect(fetch).toHaveBeenCalledWith("http://127.0.0.1:8080/api/cities", { headers: {}, cache: "no-store" });
});

test.each([401, 404, 500])("gives null for status %i", async (status) => {
  fetch.mockResolvedValue(Response.json({ error: { code: "x" } }, { status }));
  expect(await readApi("/me")).toBeNull();
});

test("gives null when the API cannot be reached or sends no JSON", async () => {
  fetch.mockRejectedValueOnce(new TypeError("fetch failed"));
  expect(await readApi("/me")).toBeNull();
  fetch.mockResolvedValueOnce(new Response("<html>"));
  expect(await readApi("/me")).toBeNull();
});

test("answers from the sample data only when it is turned on", async () => {
  vi.stubEnv("SAMPLE_API", "1");
  expect(await readApi<unknown[]>("/cities")).not.toHaveLength(0);
  expect(await readApi("/nothing-here")).toBeNull();
  expect(fetch).not.toHaveBeenCalled();
});
