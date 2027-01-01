import type { Page } from "@playwright/test";
import type { City, MapArea, NeighborhoodDetail } from "../src/lib/types";
import { expect, test } from "./site";

/** Isfahan is in the sample API, locked and without a map. Here it is open, as after an admin added its places. */
const areas: MapArea[] = ["Old Town", "Bridge Side", "Armenian Quarter", "New Park", "Mill Hill"].map((name, i) => ({
  id: 9000 + i, name, slug: name.toLowerCase().replaceAll(" ", "-"), status: i === 4 ? "locked" : "open", score: null,
}));

async function openIsfahan(page: Page) {
  await page.route(/\/api\/cities$/, async (route) => {
    const answer = await route.fetch();
    const cities = (await answer.json()) as City[];
    await route.fulfill({ response: answer, json: cities.map((city) => (city.slug === "isfahan" ? { ...city, status: "open", open_count: 4, total_count: 5 } : city)) });
  });
  await page.route(/\/api\/(admin\/)?cities\/isfahan\/(map|neighborhoods)$/, (route) => route.fulfill({ json: areas }));
  await page.route(/\/api\/cities\/isfahan\/cats$/, (route) => route.fulfill({ json: [] }));
  await page.route(/\/api\/cities\/isfahan\/neighborhoods\/old-town$/, (route) => route.fulfill({ json: { ...areas[0]!, city_slug: "isfahan", safety: [], my_rating: null } satisfies NeighborhoodDetail }));
}

test("a city without shapes works for visitors", async ({ page }) => {
  await openIsfahan(page);
  await page.goto("/cities");
  await page.getByRole("link", { name: /Isfahan/ }).click();
  await expect(page).toHaveURL(/\/isfahan$/);
  await expect(page.getByRole("button", { name: /^Old Town, not enough ratings yet/ })).toBeAttached();
  await expect(page.getByRole("contentinfo")).toHaveCount(0);
  const note = page.getByText("These tiles do not show where the neighbourhoods are.");
  await expect(note).toBeVisible();
  // Nothing lies over either end of it.
  const inSight = await note.evaluate((element) => {
    const { left, right, top, height } = element.getBoundingClientRect();
    return [left + 12, right - 12].map((x) => document.elementFromPoint(x, top + height / 2) === element);
  });
  expect(inSight).toEqual([true, true]);

  await page.getByRole("combobox", { name: "Search places and cats" }).fill("old tow");
  await page.getByRole("option", { name: /^Old Town/ }).first().click();
  await expect(page.getByRole("region", { name: "Old Town", exact: true })).toBeVisible();

  await page.goto("/neighborhoods?city=isfahan");
  await expect(page.getByRole("link", { name: /Armenian Quarter/ })).toBeVisible();
  await page.getByLabel("Search a neighbourhood").fill("bridge");
  await expect(page.getByRole("main").getByRole("listitem").filter({ hasText: "Bridge Side" })).toBeVisible();
  await expect(page.getByRole("link", { name: /Armenian Quarter/ })).toHaveCount(0);
});

test("a city without shapes works for admins", async ({ page, logIn }) => {
  await openIsfahan(page);
  await logIn("owner");
  await page.goto("/admin?city=isfahan");
  await expect(page.getByText("4 of 5")).toBeVisible();
  await page.goto("/admin/neighborhoods?city=isfahan");
  await expect(page.getByRole("button", { name: "Lock Old Town" })).toBeVisible();
  await page.getByRole("button", { name: "Map", exact: true }).click();
  await expect(page.locator(".tile")).toHaveCount(5);
});

test("a locked city leads to the others", async ({ page }) => {
  await page.goto("/isfahan");
  await page.getByRole("main").getByRole("link", { name: "See other cities" }).click();
  await expect(page).toHaveURL(/\/cities$/);
});
