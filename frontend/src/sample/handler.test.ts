import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import type { Content, Me, NeighborhoodDetail, Page } from "@/lib/types";
import { samplePassword } from "./data";
import { handleSample } from "./handler";

vi.mock("next/headers", () => ({ cookies: async () => ({ get: () => undefined }) }));

let store = "";
beforeEach(() => {
  store = crypto.randomUUID();
});

const call = (method: string, path: string, options: { session?: string; body?: Record<string, unknown>; query?: string; store?: string } = {}) =>
  handleSample({ store, method, path, session: options.session, body: options.body, query: new URLSearchParams(options.query), ...(options.store && { store: options.store }) });
const login = (name: string) => call("POST", "/auth/login", { body: { email: `${name}@example.test`, password: samplePassword } }).session!.id;
const firstPost = (slug = "tajrish", session?: string) => (call("GET", `/cities/tehran/neighborhoods/${slug}/contents`, { session }).body as Page<Content>).items[0]!;

describe("sample accounts", () => {
  it("logs in, answers me and logs out", () => {
    const session = login("neda");
    expect((call("GET", "/me", { session }).body as Me).display_name).toBe("Neda");
    expect(call("POST", "/auth/logout", { session }).status).toBe(204);
    expect(call("GET", "/me", { session }).status).toBe(401);
  });

  it("gives the same answer for an unknown email and a wrong password", () => {
    const unknown = call("POST", "/auth/login", { body: { email: "nobody@example.test", password: samplePassword } });
    const wrong = call("POST", "/auth/login", { body: { email: "neda@example.test", password: "not-this-one" } });
    expect(unknown).toEqual(wrong);
    expect(wrong.status).toBe(401);
  });

  it("keeps 30 days only when asked", () => {
    const body = { email: "neda@example.test", password: samplePassword };
    expect(call("POST", "/auth/login", { body }).session?.days).toBe(7);
    expect(call("POST", "/auth/login", { body: { ...body, stay_signed_in: true } }).session?.days).toBe(30);
  });

  it("refuses an email that is in use", () => {
    expect(call("POST", "/auth/register", { body: { display_name: "N", email: "NEDA@example.test", password: "long-enough" } }).status).toBe(409);
  });
});

describe("sample posts", () => {
  const words = (posts: Content[]) => posts.map((post) => post.title || post.body);

  it("are all different among the newest of every person", () => {
    for (const person of [2, 3, 4, 6]) {
      const posts = (call("GET", `/users/${person}/contents`).body as Page<Content>).items;
      expect(posts.length, `person ${person}`).toBeGreaterThan(9);
      expect(new Set(words(posts)).size, `person ${person}`).toBe(posts.length);
    }
  });

  it("are all different in one place, and between places", () => {
    const [tajrish, vanak] = ["tajrish", "vanak"].map((slug) => (call("GET", `/cities/tehran/neighborhoods/${slug}/contents`).body as Page<Content>).items);
    expect(new Set(words(tajrish!)).size).toBe(tajrish!.length);
    expect(tajrish!.map((post) => post.score)).not.toEqual(vanak!.map((post) => post.score));
    expect(tajrish!.length).toBeGreaterThan(1);
  });

  it("name the place they are about", () => {
    const posts = (call("GET", "/users/2/contents").body as Page<Content>).items;
    expect(words(posts).join()).not.toContain("{place}");
  });
});

describe("sample rules", () => {
  it("guest cannot vote", () => {
    expect(call("PUT", `/contents/${firstPost().id}/vote`, { body: { value: 1 } }).status).toBe(401);
  });

  it("banned user can read but not vote or rate", () => {
    const session = login("kian");
    expect(call("GET", "/cities/tehran/neighborhoods/tajrish", { session }).status).toBe(200);
    expect(call("PUT", `/contents/${firstPost().id}/vote`, { session, body: { value: 1 } }).status).toBe(403);
    expect(call("PUT", "/cities/tehran/neighborhoods/tajrish/rating", { session, body: {} }).status).toBe(403);
  });

  it("locked neighbourhood cannot be opened or written in", () => {
    const session = login("neda");
    expect(call("GET", "/cities/tehran/neighborhoods/punak").status).toBe(404);
    expect(call("POST", "/cities/tehran/neighborhoods/punak/contents", { session, body: { kind: "tip", title: "a", body: "" } }).status).toBe(404);
  });

  it("changes and clears a vote", () => {
    const session = login("neda");
    const post = firstPost();
    const vote = (value: number) => call("PUT", `/contents/${post.id}/vote`, { session, body: { value } }).body;
    expect(vote(1)).toEqual({ score: post.score + 1, my_vote: 1 });
    expect(vote(-1)).toEqual({ score: post.score - 1, my_vote: -1 });
    expect(vote(0)).toEqual({ score: post.score, my_vote: 0 });
  });

  it("shows no score until there are enough ratings", () => {
    const rating = { overall: 5, day_safety: 5, night_safety: 5, theft_risk: 1, solo_comfort: 5, familiarity: 3 };
    const rate = (name: string) => call("PUT", "/cities/tehran/neighborhoods/jahad/rating", { session: login(name), body: rating }).body as NeighborhoodDetail;
    expect(rate("neda").score?.overall).toBeNull();
    expect(rate("mina").score?.overall).toBeCloseTo(4.67);
  });

  it("only the author can edit or delete", () => {
    const other = login("omid");
    const tip = call("POST", "/cities/tehran/neighborhoods/tajrish/contents", { session: login("neda"), body: { kind: "tip", title: "Mine", body: "" } }).body as Content;
    expect(call("PATCH", `/contents/${tip.id}`, { session: other, body: { title: "x", body: "" } }).status).toBe(403);
    expect(call("DELETE", `/contents/${tip.id}`, { session: other }).status).toBe(403);
  });

  it("refuses unsafe photo links and incomplete safety notes", () => {
    const session = login("neda");
    const create = (body: Record<string, unknown>) => call("POST", "/cities/tehran/neighborhoods/tajrish/contents", { session, body: { title: "", body: "", ...body } }).status;
    expect(create({ kind: "photo", url: "javascript:alert(1)" })).toBe(400);
    expect(create({ kind: "photo", url: "https://example.test/a.jpg" })).toBe(201);
    expect(create({ kind: "note", option_ids: [1] })).toBe(400);
    expect(create({ kind: "note", option_ids: [1, 4] })).toBe(201);
  });
});

describe("sample admin", () => {
  it("refuses guests and ordinary users", () => {
    const session = login("neda");
    for (const path of ["/admin/me", "/admin/stats", "/admin/reports", "/admin/users", "/admin/settings", "/admin/team"]) {
      expect(call("GET", path).status).toBe(401);
      expect(call("GET", path, { session }).status).toBe(403);
    }
  });

  it("checks each permission", () => {
    const session = login("admin");
    expect(call("GET", "/admin/reports", { session }).status).toBe(200);
    expect(call("GET", "/admin/settings", { session }).status).toBe(403);
    expect(call("GET", "/admin/applications", { session }).status).toBe(403);
  });

  it("opens a neighbourhood for everyone", () => {
    const session = login("admin");
    const areas = call("GET", "/admin/cities/tehran/neighborhoods", { session }).body as { id: number; slug: string }[];
    const punak = areas.find((a) => a.slug === "punak")!;
    expect(call("PATCH", "/admin/cities/tehran/neighborhoods", { session, body: { ids: [punak.id], status: "open" } }).status).toBe(204);
    expect((call("GET", "/cities/tehran/neighborhoods/punak").body as NeighborhoodDetail).score?.overall).toBeNull();
  });

  it("stops a banned admin and protects the owner", () => {
    const admin = login("admin");
    expect(call("POST", "/admin/users/1/ban", { session: admin, body: { reason: "no" } }).status).toBe(403);
    expect(call("POST", "/admin/users/2/ban", { session: login("owner"), body: { reason: "Testing" } }).status).toBe(201);
    expect(call("GET", "/admin/reports", { session: admin }).status).toBe(403);
  });

  it("removes a reported post", () => {
    const session = login("admin");
    const [report] = (call("GET", "/admin/reports", { session }).body as { items: { id: number; content: Content }[] }).items;
    call("POST", `/admin/reports/${report!.id}/resolve`, { session, body: { upheld: true } });
    expect(call("PUT", `/contents/${report!.content.id}/vote`, { session, body: { value: 1 } }).status).toBe(404);
  });
});

it("keeps stores separate", () => {
  const session = login("neda");
  expect(call("GET", "/me", { session, store: "another" }).status).toBe(401);
});

describe("route", () => {
  afterEach(() => vi.unstubAllEnvs());
  const ask = async () => {
    const { GET } = await import("@/app/api/[...path]/route");
    return GET(new Request("http://localhost/api/health"), { params: Promise.resolve({ path: ["health"] }) });
  };

  it("is off unless it is enabled", async () => {
    vi.stubEnv("SAMPLE_API", "");
    expect((await ask()).status).toBe(404);
  });

  it("answers when enabled", async () => {
    vi.stubEnv("SAMPLE_API", "1");
    const response = await ask();
    expect(await response.json()).toEqual({ status: "ok" });
  });
});
