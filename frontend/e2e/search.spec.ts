import { expect, test } from "./site";

test("the header finds a cat from any page, and remembers it", async ({ page }) => {
  await page.goto("/help");
  const field = page.getByRole("combobox", { name: "Search places and cats" });
  await field.fill("anar");
  await page.getByRole("option", { name: /^Anar/ }).click();
  await expect(page).toHaveURL(/\/tehran\?place=bazaar/);
  await page.goto("/about");
  await field.click();
  await expect(page.getByRole("group", { name: "Recent searches" }).getByRole("option", { name: /^Anar/ })).toBeVisible();
});

test("a search stays in the address, also after going back", async ({ page }) => {
  await page.goto("/cats/friends");
  await page.getByRole("searchbox", { name: "Search by cat, person or place" }).fill("anar");
  await expect(page.getByText("1 cat", { exact: true })).toBeVisible();
  await expect(page).toHaveURL(/\?q=anar/);
  await page.getByRole("main").getByRole("link", { name: "Bazaar, Tehran" }).click();
  await expect(page).toHaveURL(/\/tehran/);
  await page.goBack();
  await expect(page.getByRole("searchbox", { name: "Search by cat, person or place" })).toHaveValue("anar");
  await expect(page.getByText("1 cat", { exact: true })).toBeVisible();
});

test("all matches open in the list, also from the list itself", async ({ page }) => {
  await page.goto("/neighborhoods?q=tajrish");
  await page.getByRole("combobox", { name: "Search places and cats" }).fill("shahrak");
  await page.getByRole("option", { name: /See all/ }).click();
  await expect(page.getByRole("searchbox", { name: "Search a neighbourhood" })).toHaveValue("shahrak");
});
