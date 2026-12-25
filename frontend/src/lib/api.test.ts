import { afterEach, describe, expect, it, vi } from "vitest";
import { api } from "./api";

const answer = (status: number, body?: unknown, headers?: HeadersInit) =>
  vi.stubGlobal("fetch", vi.fn(async () => new Response(body === undefined ? null : JSON.stringify(body), { status, headers })));

afterEach(() => vi.unstubAllGlobals());

describe("api client", () => {
  it("sends and reads JSON", async () => {
    answer(200, { id: 1 });
    await expect(api.post("/things", { name: "a" })).resolves.toEqual({ id: 1 });
    expect(fetch).toHaveBeenCalledWith("/api/things", expect.objectContaining({ method: "POST", body: '{"name":"a"}' }));
  });

  it("accepts an empty answer", async () => {
    answer(204);
    await expect(api.delete("/things/1")).resolves.toBeUndefined();
  });

  it("turns an API error into a typed error", async () => {
    answer(409, { error: { code: "conflict", message: "taken" } });
    await expect(api.get("/x")).rejects.toMatchObject({ status: 409, code: "conflict", message: "taken" });
  });

  it("reads Retry-After", async () => {
    answer(429, { error: { code: "too_many", message: "slow down" } }, { "Retry-After": "90" });
    await expect(api.get("/x")).rejects.toMatchObject({ code: "too_many_attempts", retryAfter: 90 });
  });

  it("handles an error that is not JSON", async () => {
    vi.stubGlobal("fetch", vi.fn(async () => new Response("<html>", { status: 502 })));
    await expect(api.get("/x")).rejects.toMatchObject({ status: 502, code: "internal" });
  });

  it("reports a network failure", async () => {
    vi.stubGlobal("fetch", vi.fn(async () => Promise.reject(new TypeError("failed"))));
    await expect(api.get("/x")).rejects.toMatchObject({ status: 0, code: "network" });
  });
});
