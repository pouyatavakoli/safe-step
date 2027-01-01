import type { Page } from "@playwright/test";
import { expect, test } from "./site";

test.use({ serviceWorkers: "allow" });

/** Waits until the service worker looks after this page. */
async function ready(page: Page) {
  await page.evaluate(async () => {
    await navigator.serviceWorker.ready;
    if (!navigator.serviceWorker.controller) await new Promise((done) => navigator.serviceWorker.addEventListener("controllerchange", done, { once: true }));
  });
}
const cityIsSaved = (page: Page, slug: string) => expect.poll(() => page.evaluate(async (one) => (await caches.has(`city-${one}`)) && Boolean(await (await caches.open(`city-${one}`)).match(`/api/cities/${one}/map`)), slug), { timeout: 15_000 }).toBe(true);
/** The address and text of everything that is saved on the device. */
const saved = (page: Page) =>
  page.evaluate(async () => {
    const all: { url: string; text: string }[] = [];
    for (const name of await caches.keys()) {
      const cache = await caches.open(name);
      for (const request of await cache.keys()) all.push({ url: new URL(request.url).pathname + new URL(request.url).search, text: await (await cache.match(request))!.text() });
    }
    return all;
  });

test("a page that is not saved says that there is no connection, and opens when it is back", async ({ page, context }) => {
  await page.goto("/help");
  await ready(page);
  await context.setOffline(true);
  await page.goto("/rules");
  await expect(page.getByRole("heading", { name: "No connection" })).toBeVisible();
  await expect(page).toHaveURL(/\/rules$/);
  await context.setOffline(false);
  await expect(page.getByRole("heading", { name: "No connection" })).toHaveCount(0);
  await expect(page.getByRole("heading", { level: 1 })).toBeVisible();
});

test("the offline page speaks the chosen language", async ({ page, context, speak }) => {
  await speak("fa");
  await page.goto("/help");
  await ready(page);
  await expect.poll(async () => (await saved(page)).find((one) => one.url === "/language")?.text).toBe("fa");
  await context.setOffline(true);
  await page.goto("/about");
  await expect(page.getByRole("heading", { name: "اتصالی نیست" })).toBeVisible();
  await expect(page.locator("html")).toHaveAttribute("dir", "rtl");
});

test("nothing about a person is ever saved", async ({ page, logIn }) => {
  // Neda wrote the unnamed review of the bazaar, and only she sees her name on it.
  await logIn("neda");
  await page.goto("/tehran?place=bazaar");
  await ready(page);
  await cityIsSaved(page, "tehran");
  await expect(page.getByText("Others do not see your name here.")).toBeVisible();
  await page.getByRole("button", { name: "Vote up" }).first().click();
  for (const path of ["/account", "/account/settings", "/admin/users", "/admin/cats?tab=donations", "/notifications", "/tehran?place=bazaar&sort=new", "/tehran?place=bazaar&aspect=phone"]) {
    await page.goto(path);
    await page.waitForLoadState("networkidle");
  }
  const all = await saved(page);
  expect(all.some((one) => one.url.startsWith("/api/cities/tehran/neighborhoods/bazaar"))).toBe(true);
  expect(all.some((one) => one.url.includes("aspect="))).toBe(false);
  expect(all.map((one) => one.url).filter((url) => /^\/(api\/(me|admin|auth|donations|notifications|users|images)|account|admin|login|notifications)/.test(url))).toEqual([]);
  for (const { url, text } of all.filter((one) => !one.url.startsWith("/_next/static/"))) {
    expect(text, url).not.toContain("example.test");
    expect(text, url).not.toMatch(/"my_vote":-?1|"author":\{[^}]*\},"anonymous":true/);
  }
});

test("a city that somebody opened works without a connection, and says how old it is", async ({ page, context }) => {
  await page.goto("/tehran");
  await ready(page);
  await cityIsSaved(page, "tehran");
  await page.goto("/tehran?place=bazaar");
  await expect(page.getByRole("region", { name: "Bazaar", exact: true }).getByText("Overall")).toBeVisible();
  // The reviews come after the scores, and both are saved.
  await expect.poll(async () => (await saved(page)).some((one) => one.url.startsWith("/api/cities/tehran/neighborhoods/bazaar/contents"))).toBe(true);

  await context.setOffline(true);
  await page.goto("/");
  await expect(page).toHaveURL(/\/tehran$/);
  await expect(page.getByText(/^Saved scores from \d\d\/\d\d\/\d{4}$/)).toBeVisible();
  await page.goto("/tehran?place=bazaar");
  const panel = page.getByRole("region", { name: "Bazaar", exact: true });
  await expect(panel.getByText("Overall")).toBeVisible();
  await expect(panel.getByRole("article").first()).toBeVisible();
  await panel.getByRole("button", { name: "Write a review" }).click();
  // The pictures of reviews say it too, because they are never saved.
  await expect(page.getByRole("status").getByText("You have no connection now.")).toBeVisible();
  await expect(page).toHaveURL(/\/tehran\?place=bazaar$/);

  await context.setOffline(false);
  await expect(page.getByText(/^Saved scores from/)).toHaveCount(0);
});

test("a whole city can be saved before a trip, and removed again", async ({ page, context }) => {
  await page.goto("/cities");
  await ready(page);
  await page.getByRole("button", { name: "Save Shiraz" }).click();
  await expect(page.getByText("Shiraz now works without internet.")).toBeVisible({ timeout: 20_000 });
  await expect(page.getByRole("listitem").filter({ hasText: /Whole city · [\d.]+ MB/ })).toHaveCount(1);

  await context.setOffline(true);
  await page.goto("/shiraz?place=hafezieh");
  const panel = page.getByRole("region").filter({ has: page.getByRole("heading", { level: 2 }) }).first();
  await expect(panel.getByText("Overall")).toBeVisible();
  await expect(panel.getByRole("article").first()).toBeVisible();
  await expect(panel.getByText(/cannot reach SafeStep/)).toHaveCount(0);
  await page.goto("/hamedan");
  await expect(page.getByRole("heading", { name: "No connection" })).toBeVisible();
  await page.getByRole("link", { name: "Shiraz" }).click();
  await expect(page.getByText(/^Saved scores from/)).toBeVisible();

  await context.setOffline(false);
  await page.goto("/cities");
  await page.getByRole("button", { name: "Remove Shiraz from this device" }).click();
  await expect(page.getByRole("button", { name: "Save Shiraz" })).toBeVisible();
  expect(await page.evaluate(() => caches.has("city-shiraz"))).toBe(false);
});

test("a new version waits until somebody wants it", async ({ page }) => {
  await page.goto("/help");
  await ready(page);
  const running = () => page.evaluate(() => new URL(navigator.serviceWorker.controller!.scriptURL).search);
  // Another address for the worker is a new version for the browser.
  await page.evaluate(async () => void (await navigator.serviceWorker.register("/sw.js?newer")));
  await expect(page.getByText("A new version of SafeStep is ready.")).toBeVisible();
  expect(await running()).toBe("");
  await Promise.all([page.waitForEvent("load"), page.getByRole("button", { name: "Use it now" }).click()]);
  await expect(page.getByRole("heading", { level: 1 })).toBeVisible();
  expect(await running()).toBe("?newer");
});

test("the browser can install the site", async ({ page }) => {
  await page.goto("/help");
  const manifest = await (await page.request.get("/manifest.webmanifest")).json();
  expect(manifest).toMatchObject({ id: "/", start_url: "/", display: "standalone" });
  for (const { src } of manifest.icons) expect((await page.request.get(src)).ok(), src).toBe(true);
});
