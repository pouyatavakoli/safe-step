import { beforeEach, describe, expect, it, vi } from "vitest";
import HomePage from "@/app/(site)/page";
import CityPage from "@/app/(site)/[city]/page";
import { handleSample, type SampleRequest } from "@/sample/handler";
import { getStore } from "@/sample/store";
import type { MapArea, Page, Report, Stats, Content } from "@/lib/types";
import { cityOnMap, hasMap, loadCity, placeName } from "./cities";
import names from "./maps/names.json";

const jar = vi.hoisted(() => new Map<string, string>());
vi.mock("next/headers", () => ({ cookies: async () => ({ get: (name: string) => (jar.has(name) ? { value: jar.get(name) } : undefined) }), headers: async () => new Headers() }));
vi.mock("next/navigation", () => ({
  redirect: (path: string) => {
    throw new Error(`redirect ${path}`);
  },
  notFound: () => {
    throw new Error("not found");
  },
  useSearchParams: () => new URLSearchParams(),
}));
beforeEach(() => jar.clear());

const home = (query: Record<string, string> = {}) => HomePage({ params: Promise.resolve({}), searchParams: Promise.resolve(query) });

describe("addresses", () => {
  it("opens Tehran first, and later the last city", async () => {
    await expect(home()).rejects.toThrow("redirect /tehran");
    jar.set("city", "nowhere");
    await expect(home()).rejects.toThrow("redirect /tehran");
  });

  it("keeps old links working", async () => {
    await expect(home({ place: "bazaar" })).rejects.toThrow("redirect /tehran?place=bazaar");
    await expect(home({ place: "a&b=/x" })).rejects.toThrow("redirect /tehran?place=a%26b%3D%2Fx");
  });

  it("does not know other cities", async () => {
    await expect(CityPage({ params: Promise.resolve({ city: "atlantis" }), searchParams: Promise.resolve({}) })).rejects.toThrow("not found");
    expect(hasMap("toString")).toBe(false);
    expect(cityOnMap("/tehran")).toBe("tehran");
    expect(cityOnMap("/cats")).toBeNull();
  });
});

describe("city files", () => {
  it("loads the shapes of a city once", () => {
    expect(loadCity("tehran")).toBe(loadCity("tehran"));
  });

  it.each(Object.keys(names))("has a name for every neighbourhood of %s, and no others", async (slug) => {
    const city = await loadCity(slug);
    expect(city.slug).toBe(slug);
    expect(new Set(city.places.map((place) => place.slug)).size).toBe(city.places.length);
    const expected = Object.fromEntries(city.places.map((place) => [place.slug, place.district ? [place.en, place.fa, place.district] : [place.en, place.fa]]));
    expect((names as Record<string, unknown>)[slug]).toEqual(expected);
    expect(city.find(city.mascot.home)).toBeDefined();
    expect(city.find(city.taxi)).toBeDefined();
    const [first] = city.places;
    expect(placeName({ city_slug: slug, neighborhood_slug: first!.slug }, "fa")).toBe(first!.fa);
  });
});

describe("two cities in the API", () => {
  let store = "";
  const call = (method: string, path: string, more: Partial<SampleRequest> = {}) => handleSample({ method, path, store, ...more });
  const login = (name: string) => call("POST", "/auth/login", { body: { email: `${name}@example.test`, password: "walk-safely-1" } }).session!.id;

  /** Yazd gets a bazaar with a reported post, so its slug exists in two cities. */
  beforeEach(() => {
    store = `cities-${Math.random()}`;
    const data = getStore(store);
    data.cities.find((city) => city.slug === "yazd")!.status = "open";
    const bazaar = data.areas.find((area) => area.slug === "bazaar")!;
    data.areas.push({ ...bazaar, id: 9001, city_slug: "yazd", ratings: new Map() });
    data.contents.push({ ...data.contents[0]!, id: 9002, title: "In Yazd", city_slug: "yazd", neighborhood_slug: "bazaar", votes: new Map() });
    data.reports.push({ ...data.reports[0]!, id: 9003, content_id: 9002, status: "open" });
  });

  it("keeps places with the same name apart", () => {
    const titles = (city: string) => (call("GET", `/cities/${city}/neighborhoods/bazaar/contents`, { query: new URLSearchParams("limit=100") }).body as Page<Content>).items.map((post) => post.title);
    expect(titles("yazd")).toEqual(["In Yazd"]);
    expect(titles("tehran")).not.toContain("In Yazd");
    expect((call("GET", "/cities/yazd/map").body as MapArea[]).map((area) => area.id)).toEqual([9001]);
    expect(call("GET", "/cities/yazd/neighborhoods/tajrish").status).toBe(404);
  });

  it("hides everything about a city that is locked", () => {
    const data = getStore(store);
    data.cities.find((city) => city.slug === "yazd")!.status = "locked";
    expect(call("GET", "/cities/yazd/map").status).toBe(404);
    expect(call("GET", "/cities/yazd/neighborhoods/bazaar").status).toBe(404);
    expect(call("GET", "/contents/9002").status).toBe(404);
  });

  it("lets a city admin manage only their city", () => {
    const session = login("admin");
    expect(call("GET", "/admin/cities/tehran/neighborhoods", { session }).status).toBe(200);
    expect(call("GET", "/admin/cities/yazd/neighborhoods", { session }).status).toBe(403);
    expect(call("PATCH", "/admin/cities/yazd/neighborhoods", { session, body: { ids: [9001], status: "locked" } }).status).toBe(403);
    // A place of another city does not slip in through the own one.
    expect(call("PATCH", "/admin/cities/tehran/neighborhoods", { session, body: { ids: [9001], status: "locked" } }).status).toBe(400);

    expect((call("GET", "/admin/reports", { session }).body as Report[]).map((report) => report.id)).not.toContain(9003);
    expect(call("POST", "/admin/reports/9003/resolve", { session, body: { upheld: true } }).status).toBe(403);
    expect(call("PATCH", "/admin/contents/9002", { session, body: { removed: true, reason: "x" } }).status).toBe(403);

    const owner = login("owner");
    expect((call("GET", "/admin/reports", { session: owner }).body as Report[]).map((report) => report.id)).toContain(9003);
    const reports = (who: string) => (call("GET", "/admin/stats", { session: who }).body as Stats).open_reports;
    expect(reports(owner)).toBe(reports(session) + 1);
  });

  it("does not open a city without a map", () => {
    const session = login("owner");
    expect(call("PATCH", "/admin/cities/2", { session, body: { status: "open" } }).status).toBe(409);
  });
});
