import { expect, test } from "./site";

test("the link is copied where the browser has no clipboard, also from a window", async ({ page }) => {
  // Browsers take these away when a site is not on HTTPS, such as on a phone that tests a computer nearby.
  await page.addInitScript(() => {
    for (const name of ["share", "clipboard"]) Object.defineProperty(navigator, name, { value: undefined, configurable: true });
  });
  const copied = page.getByText("Link copied");
  const pasted = async () => {
    await page.goto("/cities");
    await page.waitForLoadState("networkidle");
    const field = page.getByRole("combobox").first();
    await field.click();
    await page.keyboard.press("ControlOrMeta+V");
    return field.inputValue();
  };

  await page.goto("/hamedan?place=shahnaz");
  await page.getByRole("region", { name: "Shahnaz" }).getByRole("button", { name: "Share" }).first().click();
  await expect(copied).toBeVisible();
  expect(await pasted()).toMatch(/\/hamedan\?place=shahnaz$/);

  await page.goto("/cats/friends");
  await page.getByRole("main").getByRole("button", { name: /Simorgh/ }).first().click();
  await page.getByRole("dialog").getByRole("button", { name: "Share" }).click();
  await expect(copied).toBeVisible();
  // Windows are on the top layer, and what opens there last stands above them.
  expect(await page.locator("[popover]").evaluate((layer) => layer.matches(":popover-open"))).toBe(true);
  expect(await pasted()).toMatch(/\?cat=\d+$/);
});
