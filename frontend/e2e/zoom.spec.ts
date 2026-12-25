import type { Page } from "@playwright/test";
import { expect, test } from "./site";

const zoomOf = (page: Page) => page.locator('[data-slug="bazaar"]').evaluate((tile) => tile.getBoundingClientRect().width);
const spotOf = (page: Page) => page.locator('[data-slug="bazaar"]').evaluate((tile) => tile.getBoundingClientRect().x);

/** Waits until the map stands still. */
async function rest(page: Page) {
  let before = -1;
  await expect
    .poll(async () => {
      const [last, now] = [before, await spotOf(page)];
      before = now;
      return Math.abs(now - last);
    }, { intervals: [120] })
    .toBeLessThan(0.05);
}

test.describe("with a trackpad or a mouse", () => {
  test.beforeEach(async ({ page }, info) => {
    test.skip(info.project.name === "phone", "Phones have no wheel");
    await page.goto("/tehran");
    await expect(page.locator(".tile.is-open").first()).toBeVisible();
    await rest(page);
  });

  const wheel = async (page: Page, turns: { deltaX?: number; deltaY: number; ctrl?: boolean }[]) => {
    const session = await page.context().newCDPSession(page);
    for (const { deltaX = 0, deltaY, ctrl } of turns) {
      await session.send("Input.dispatchMouseEvent", { type: "mouseWheel", x: 640, y: 400, deltaX, deltaY, modifiers: ctrl ? 2 : 0 });
    }
  };

  test("a pinch zooms the map as much as the fingers spread, and not the page", async ({ page }) => {
    const before = await zoomOf(page);
    // Twenty small steps that together double the distance between the fingers.
    await wheel(page, Array.from({ length: 20 }, () => ({ deltaY: (-100 * Math.LN2) / 20, ctrl: true })));
    await expect.poll(async () => (await zoomOf(page)) / before).toBeGreaterThan(1.9);
    await rest(page);
    expect((await zoomOf(page)) / before).toBeLessThan(2.1);
    expect(await page.evaluate(() => [window.visualViewport!.scale, window.devicePixelRatio])).toEqual([1, 1]);
  });

  test("two fingers slide the map without zooming", async ({ page }) => {
    const [zoom, spot] = [await zoomOf(page), await spotOf(page)];
    await wheel(page, Array.from({ length: 10 }, () => ({ deltaX: 6, deltaY: 3 })));
    await expect.poll(() => spotOf(page)).toBeLessThan(spot - 40);
    expect(await zoomOf(page)).toBeCloseTo(zoom, 0);
  });

  test("the wheel, the buttons and the keyboard zoom, up to a limit", async ({ page }) => {
    const before = await zoomOf(page);
    await wheel(page, [{ deltaY: -120 }]);
    await expect.poll(() => zoomOf(page)).toBeGreaterThan(before * 1.3);
    await rest(page);
    const closer = await zoomOf(page);
    await page.locator('.tile.is-open[role="button"]').first().focus();
    await page.keyboard.press("-");
    await expect.poll(() => zoomOf(page)).toBeLessThan(closer * 0.7);

    const zoomIn = page.getByRole("button", { name: "Zoom in" });
    await expect(zoomIn).toHaveAttribute("aria-disabled", "false");
    await expect(async () => {
      if ((await zoomIn.getAttribute("aria-disabled")) === "false") await zoomIn.click({ timeout: 500 });
      await expect(zoomIn).toHaveAttribute("aria-disabled", "true", { timeout: 300 });
    }).toPass();
  });
});

test.describe("with fingers", () => {
  test.beforeEach(async ({ page }, info) => {
    test.skip(info.project.name !== "phone", "Only for touch screens");
    await page.goto("/tehran");
    await expect(page.locator(".tile.is-open").first()).toBeVisible();
    await rest(page);
  });

  const touches = async (page: Page) => {
    const session = await page.context().newCDPSession(page);
    // A real screen says when it was touched. Here every event comes 16 ms after the one before, also on a busy computer.
    let time = Date.now() / 1000;
    return (type: "touchStart" | "touchMove" | "touchEnd", ...spots: [number, number][]) =>
      session.send("Input.dispatchTouchEvent", { type, touchPoints: spots.map(([x, y], id) => ({ x, y, id })), timestamp: (time += 0.016) });
  };

  test("a second finger may land later, and anywhere", async ({ page }) => {
    const touch = await touches(page);
    const before = await zoomOf(page);
    const cat = (await page.locator(".living-cat").first().boundingBox())!;
    const spot: [number, number] = [cat.x + cat.width / 2, cat.y + cat.height / 2];
    await touch("touchStart", [60, 250]);
    await touch("touchStart", [60, 250], spot);
    for (let i = 1; i <= 10; i++) await touch("touchMove", [60 - i * 3, 250 - i * 8], [spot[0] + i * 4, spot[1] + i * 8]);
    await touch("touchEnd");
    expect(await zoomOf(page)).toBeGreaterThan(before * 1.2);
    await expect(page.getByRole("dialog")).toHaveCount(0);
  });

  test("a double tap goes closer, and a flick slides on", async ({ page }) => {
    const before = await zoomOf(page);
    const at = await page.locator(".tile:not(.is-open)").evaluateAll((tiles) => {
      for (const tile of tiles) {
        const box = tile.getBoundingClientRect();
        const [x, y] = [box.x + box.width / 2, box.y + box.height / 2];
        if (x > 60 && x < 330 && y > 150 && y < 500 && tile.contains(document.elementFromPoint(x, y))) return [x, y];
      }
    });
    const touch = await touches(page);
    for (let i = 0; i < 2; i++) {
      await touch("touchStart", [at![0]!, at![1]!]);
      await touch("touchEnd");
    }
    await expect.poll(() => zoomOf(page)).toBeGreaterThan(before * 1.8);
    await rest(page);

    const start = await spotOf(page);
    await touch("touchStart", [300, 400]);
    for (let i = 1; i <= 6; i++) await touch("touchMove", [300 - i * 20, 400]);
    await touch("touchEnd");
    // The finger moved 120 pixels. The map goes further.
    await expect.poll(() => spotOf(page)).toBeLessThan(start - 145);
  });
});
