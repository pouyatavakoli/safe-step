import { expect, test } from "./site";

for (const city of ["tehran", "hamedan", "shiraz"]) {
  test(`nothing on the map of ${city} covers something else`, async ({ page }) => {
    await page.emulateMedia({ reducedMotion: "reduce" });
    await page.goto(`/${city}`);
    await expect(page.locator(".tile.is-open").first()).toBeVisible();
    for (let step = 0; step < 4; step++) {
      if (step) await page.getByRole("button", { name: "Zoom in" }).click();
      await page.waitForTimeout(300);
      const covered = await page.evaluate(() => {
        const kinds = { score: ".token", name: ".tokens .name", landmark: ".landmark:not(.is-away)", cat: ".living-cat svg", mascot: ".board .cat" };
        const all = Object.entries(kinds).flatMap(([kind, find]) => [...document.querySelectorAll(find)].map((element) => ({ kind, of: element.closest(".tokens > g"), box: element.getBoundingClientRect() })));
        const found: string[] = [];
        all.forEach((a, i) =>
          all.slice(i + 1).forEach((b) => {
            if (a.of && a.of === b.of) return;
            const width = Math.min(a.box.right, b.box.right) - Math.max(a.box.left, b.box.left);
            const height = Math.min(a.box.bottom, b.box.bottom) - Math.max(a.box.top, b.box.top);
            const share = width > 0 && height > 0 ? (width * height) / Math.min(a.box.width * a.box.height, b.box.width * b.box.height) : 0;
            // The frame of a cat has an empty edge around the drawing.
            if (share > ([a.kind, b.kind].includes("cat") ? 0.15 : 0.25)) found.push(`${a.kind} and ${b.kind}: ${share.toFixed(2)}`);
          }),
        );
        return found;
      });
      expect.soft(covered, `zoom step ${step}`).toEqual([]);
    }
  });
}

for (const [width, height] of [[390, 844], [820, 1180], [844, 390], [1024, 768], [1440, 900]] as const) {
  test(`the first view keeps scores clear of buttons and legend at ${width} × ${height}`, async ({ page }) => {
    await page.setViewportSize({ width, height });
    for (const city of ["tehran", "hamedan", "shiraz"]) {
      await page.goto(`/${city}`);
      await expect(page.locator(".tile.is-open").first()).toBeVisible();
      await page.waitForTimeout(300);
      const covered = await page.evaluate(() => {
        const boxes = [...document.querySelectorAll(".board > :not(.layer)")].map((one) => one.getBoundingClientRect());
        return [...document.querySelectorAll(".tokens .disc")].filter((disc) => {
          const { left, right, top, bottom } = disc.getBoundingClientRect();
          return boxes.some((box) => box.left < right - 2 && box.right > left + 2 && box.top < bottom - 2 && box.bottom > top + 2);
        }).length;
      });
      // A phone on its side is too low for a tall city and the buttons.
      expect.soft(covered, city).toBeLessThanOrEqual(height < 500 ? 3 : 0);
    }
  });
}
