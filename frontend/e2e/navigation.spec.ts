import { expect, test } from "./site";

test("nobody needs the buttons of the browser", async ({ page }) => {
  await page.goto("/cats");
  await page.getByRole("link", { name: "See all cats and their people" }).click();
  await page.getByRole("button", { name: /^Meet / }).first().click();
  const title = page.getByRole("dialog").getByRole("heading");
  const first = await title.textContent();
  await page.getByRole("button", { name: /^Next: / }).click();
  await expect(title).not.toHaveText(first!);
  await page.getByRole("button", { name: /^Previous: / }).click();
  await expect(title).toHaveText(first!);
  await page.keyboard.press("Escape");
  await expect(page.getByRole("dialog")).toHaveCount(0);
  await expect(page.getByRole("button", { name: /^Meet / }).first()).toBeFocused();
  await page.getByRole("link", { name: "Back", exact: true }).click();
  await expect(page).toHaveURL(/\/cats$/);
});

test("the arrows of a neighbourhood move the map, and one step back leaves it", async ({ page }) => {
  await page.goto("/tehran");
  await page.getByRole("combobox").fill("tajrish");
  await page.keyboard.press("Enter");
  const panel = page.getByRole("region", { name: "Tajrish", exact: true });
  await expect(panel).toBeVisible();
  for (let i = 0; i < 3; i++) await page.getByRole("button", { name: /^Next: / }).click();
  await expect(panel).toHaveCount(0);
  await expect(page.getByRole("button", { name: /^Next: / })).toBeFocused();
  await page.goBack();
  await expect(page).toHaveURL(/\/tehran$/);
});

test("somebody from outside gets to the map from a page of text", async ({ page }) => {
  await page.goto("/help");
  await page.getByRole("link", { name: "Back", exact: true }).click();
  await expect(page).toHaveURL(/\/tehran$/);
});
