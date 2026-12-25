import { expect, test } from "./site";

const lists = ["neighborhoods", "cities", "posts", "users", "cats", "cats?tab=donations"];

for (const width of [320, 390, 768, 1024, 1280]) {
  test(`everything in an admin table is in sight at ${width} pixels`, async ({ page, logIn }) => {
    await page.setViewportSize({ width, height: 844 });
    await logIn("owner");
    for (const list of lists) {
      await page.goto(`/admin/${list}`);
      const rows = page.locator(".data-table tbody tr");
      await expect(rows.first()).toBeVisible();
      const outside = await page.locator(".data-table tbody :is(th, td):not(.pick)").evaluateAll((cells) => {
        return cells.filter((cell) => {
          // Cards leave out a cell without buttons.
          if (!cell.getClientRects().length) return false;
          const frame = cell.closest("[role=region]")!.getBoundingClientRect();
          return cell.getBoundingClientRect().right > frame.right + 1 || cell.getBoundingClientRect().left < frame.left - 1 || cell.scrollWidth > cell.clientWidth + 1;
        }).map((cell) => cell.textContent);
      });
      expect(outside, list).toEqual([]);
      const beside = await page.locator(".data-table.is-cards tbody td[data-label]").evaluateAll((cells) =>
        cells.filter((cell) => {
          const buttons = cell.closest("tr")!.querySelector(".actions:not(:empty)")?.getBoundingClientRect();
          return buttons && cell.getBoundingClientRect().top < buttons.bottom && cell !== cell.closest("tr")!.querySelector("td, th");
        }).length,
      );
      expect(beside, `values beside the buttons of ${list}`).toBe(0);
    }
  });
}

test("a card says what each value is", async ({ page, logIn }) => {
  await page.setViewportSize({ width: 390, height: 844 });
  await logIn("owner");
  for (const list of lists) {
    await page.goto(`/admin/${list}`);
    await expect(page.locator(".data-table tbody tr").first()).toBeVisible();
    expect(await page.locator(".data-table tbody td:not([data-label], .actions, .pick)").count(), list).toBe(0);
  }
  await page.goto("/admin/neighborhoods");
  await page.getByRole("checkbox").first().check();
  expect(await page.getByRole("checkbox", { checked: true }).count()).toBeGreaterThan(10);
});
