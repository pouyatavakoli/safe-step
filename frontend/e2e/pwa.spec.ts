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
  await logIn("owner");
  await page.goto("/account");
  await ready(page);
  for (const path of ["/account", "/account/settings", "/admin/users", "/admin/cats?tab=donations", "/notifications", "/tehran?place=bazaar"]) {
    await page.goto(path);
    await page.waitForLoadState("networkidle");
  }
  const all = await saved(page);
  expect(all.length).toBeGreaterThan(5);
  expect(all.map((one) => one.url).filter((url) => /^\/(api\/(me|admin|auth|donations|notifications)|account|admin|login|notifications)/.test(url))).toEqual([]);
  for (const { url, text } of all.filter((one) => !one.url.startsWith("/_next/static/"))) {
    expect(text, url).not.toContain("example.test");
    expect(text, url).not.toContain("Arash");
  }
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
