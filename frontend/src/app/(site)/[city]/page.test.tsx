import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { handleSample } from "@/sample/handler";
import type { Cat } from "@/lib/types";
import { generateMetadata } from "./page";

const jar = vi.hoisted(() => new Map<string, string>());
vi.mock("next/headers", () => ({
  cookies: async () => ({ get: (name: string) => (jar.has(name) ? { name, value: jar.get(name)! } : undefined) }),
  headers: async () => new Headers(),
}));
vi.mock("next/navigation", () => ({ notFound: vi.fn(), usePathname: () => "/tehran", useRouter: () => ({}), useSearchParams: () => new URLSearchParams() }));

beforeEach(() => {
  jar.clear();
  jar.set("sample_store", crypto.randomUUID());
  vi.stubEnv("SAMPLE_API", "1");
});
afterEach(() => {
  vi.unstubAllEnvs();
  vi.unstubAllGlobals();
});

const preview = (searchParams: Record<string, string>) => generateMetadata({ params: Promise.resolve({ city: "tehran" }), searchParams: Promise.resolve(searchParams) });

it("names the cat in the preview of a shared link", async () => {
  const cats = handleSample({ store: jar.get("sample_store")!, method: "GET", path: "/cities/tehran/cats" }).body as Cat[];
  const cat = cats.find((one) => one.owner)!;
  const place = (await preview({ place: cat.neighborhood_slug })).title!.toString().replace(", Tehran", "");
  const found = await preview({ cat: String(cat.id) });
  expect(found.title).toBe(`${cat.name} the cat lives in ${place}`);
  expect(found.description).toBe(`Meet ${cat.name} on the map of Tehran. You can give a cat a home too.`);
  expect(found.openGraph).toEqual((await preview({})).openGraph);
  expect(JSON.stringify(found)).not.toContain(cat.owner!.display_name);

  jar.set("locale", "fa");
  expect((await preview({ cat: String(cat.id) })).description).toBe(`با ${cat.name} روی نقشهٔ تهران آشنا شوید. شما هم می‌توانید به گربه‌ای خانه بدهید.`);
});

it("keeps the preview of the city for an unknown cat", async () => {
  const [city, place] = [await preview({}), await preview({ place: "tajrish" })];
  expect(city.title).toBe("Safety map of Tehran");
  for (const cat of ["999999", "abc", "", "1".repeat(16)]) {
    expect(await preview({ cat })).toEqual(city);
    expect(await preview({ cat, place: "tajrish" })).toEqual(place);
  }

  vi.stubEnv("SAMPLE_API", "");
  const fetch = vi.fn(async () => Promise.reject(new TypeError("down")));
  vi.stubGlobal("fetch", fetch);
  expect(await preview({ cat: "1" })).toEqual(city);
  expect(fetch).toHaveBeenCalledOnce();
});
