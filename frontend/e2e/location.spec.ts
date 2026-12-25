import { expect, test } from "./site";

const find = (page: import("@playwright/test").Page) => page.getByRole("button", { name: "Show where I am" }).click();

test("the location button opens the neighbourhood around the visitor, also in another city", async ({ page, context }) => {
  await context.grantPermissions(["geolocation"]);
  await context.setGeolocation({ latitude: 29.6255, longitude: 52.5583 });
  await page.goto("/tehran");
  await find(page);
  await expect(page).toHaveURL(/\/shiraz\?place=/);
  await expect(page.getByRole("img", { name: "You are here" })).toBeVisible();
  // The dot stands on the pin's neighbourhood.
  await expect(async () => {
    const [dot, tile] = [(await page.getByRole("img", { name: "You are here" }).boundingBox())!, (await page.locator(".tile.is-selected").boundingBox())!];
    expect(dot.x + 10).toBeGreaterThan(tile.x);
    expect(dot.x + 10).toBeLessThan(tile.x + tile.width);
  }).toPass();
});

test("a city that is not open gets a friendly card", async ({ page, context }) => {
  await context.grantPermissions(["geolocation"]);
  await context.setGeolocation({ latitude: 32.657, longitude: 51.677 });
  await page.goto("/tehran");
  await find(page);
  await expect(page.getByRole("heading", { name: "We are still building Isfahan" })).toBeVisible();
  await page.getByRole("link", { name: "Open cities" }).click();
  await expect(page).toHaveURL(/\/cities$/);
});

test("without permission it says what to do", async ({ page }) => {
  await page.goto("/tehran");
  await find(page);
  await expect(page.getByRole("heading", { name: "SafeStep may not see your location" })).toBeVisible();
  await page.keyboard.press("Escape");
  await expect(page.getByRole("dialog")).toHaveCount(0);
});
