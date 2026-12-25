import { expect, test } from "./site";

const meta = (html: string, name: string) => new RegExp(`<meta (?:property|name)="${name}" content="([^"]*)"`).exec(html)?.[1];

test("a shared link shows the city or neighbourhood, a sentence and a picture", async ({ request }) => {
  const read = async (path: string, language = "en") => (await request.get(path, { headers: { "Accept-Language": language } })).text();
  const place = await read("/tehran?place=bazaar");
  expect(meta(place, "og:title")).toBe("Bazaar, Tehran · SafeStep");
  expect(meta(place, "og:description")).toContain("How safe people find Bazaar, Tehran");
  expect(meta(place, "twitter:card")).toBe("summary_large_image");
  expect(meta(await read("/shiraz"), "og:title")).toBe("Safety map of Shiraz · SafeStep");
  // Nobody can put their own words into the title of a link.
  expect(meta(await read("/tehran?place=free-money"), "og:title")).toBe("Safety map of Tehran · SafeStep");
  expect(meta(await read("/posts/1000"), "og:title")).toBe("Lovely after sunset, bring a coat · SafeStep");

  for (const [path, language] of [["/tehran", "en"], ["/hamedan", "en"], ["/shiraz", "fa"], ["/about", "fa"]] as const) {
    const picture = new URL(meta(await read(path, language), "og:image")!);
    expect(picture.pathname).toMatch(new RegExp(`-${language}\\.jpg$`));
    const answer = await request.get(picture.pathname);
    expect(answer.headers()["content-type"]).toBe("image/jpeg");
    expect((await answer.body()).length).toBeLessThan(300_000);
  }
});

test("a shared cat opens on the map", async ({ page }) => {
  const [cat] = (await (await page.request.get("/api/cities/shiraz/cats")).json()) as { id: number; name: string }[];
  await page.goto(`/shiraz?cat=${cat!.id}`);
  const dialog = page.getByRole("dialog");
  await expect(dialog.getByRole("heading", { name: cat!.name })).toBeVisible();
  await expect(dialog.getByRole("button", { name: "Share" })).toBeVisible();
  await dialog.getByRole("button", { name: "Close" }).click();
  await expect(page).toHaveURL(/\/shiraz$/);
});

test("every admin page has its own title", async ({ page, logIn }) => {
  await logIn("owner");
  const titles = new Set<string>();
  const paths = ["", "/neighborhoods", "/cities", "/reports", "/posts", "/users", "/team", "/safety", "/cats", "/settings"];
  for (const path of paths) {
    await page.goto(`/admin${path}`);
    titles.add(await page.title());
  }
  expect(titles.size).toBe(paths.length);
});
