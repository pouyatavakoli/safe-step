import type { Page } from "@playwright/test";
import { expect, findPlace, test } from "./site";

test.beforeEach(({}, info) => test.skip(info.project.name !== "phone", "Only for touch screens"));

type Spot = [x: number, y: number];

/** Sends real touches, so the browser itself decides what they do. */
async function fingers(page: Page) {
  const session = await page.context().newCDPSession(page);
  const send = (type: "touchStart" | "touchMove" | "touchEnd", spots: Spot[]) =>
    session.send("Input.dispatchTouchEvent", { type, touchPoints: spots.map(([x, y], id) => ({ x, y, id })) });
  return async (from: Spot[], to: Spot[]) => {
    await send("touchStart", from);
    for (let i = 1; i <= 12; i++) {
      await send("touchMove", from.map(([x, y], n) => [x + ((to[n]![0] - x) * i) / 12, y + ((to[n]![1] - y) * i) / 12]));
      await page.waitForTimeout(16);
    }
    // A pause, so this is a drag and not a flick.
    await page.waitForTimeout(120);
    await send("touchMove", to);
    await send("touchEnd", []);
  };
}

const sizes = [
  [320, 568],
  [360, 740],
  [390, 844],
  [768, 1024],
  [820, 1180],
  [1024, 768],
  [844, 390],
] as const;
const paths = ["/", "/tehran?place=bazaar", "/hamedan", "/shiraz", "/shiraz?place=hafezieh", "/hamedan?place=hegmataneh", "/neighborhoods", "/cities", "/cats", "/cats/give", "/cats/friends", "/account?tab=cats", "/account?tab=replies", "/admin/cats", "/admin/cats?tab=donations", "/admin/posts", "/posts/1000", "/account", "/account/settings", "/notifications", "/help", "/admin", "/admin/neighborhoods", "/admin/reports", "/admin/users", "/admin/team", "/admin/safety", "/admin/cities", "/admin/settings", "/users/4", "/about", "/rules", "/tehran?place=punak"];

for (const [width, height] of sizes) {
  test(`every page fits ${width} × ${height}, with room for fingers`, async ({ page, logIn, speak }) => {
    test.slow();
    await page.setViewportSize({ width, height });
    await page.emulateMedia({ reducedMotion: "reduce" });
    await logIn("owner");
    if (width === 320 || width === 820) await speak("fa");
    for (const path of paths) {
      await page.goto(path);
      await expect(page.locator("main, [role=main]").first()).toBeVisible();
      await page.waitForLoadState("networkidle");
      const problems = await page.evaluate(() => {
        const found: string[] = [];
        const wide = document.documentElement.scrollWidth - document.documentElement.clientWidth;
        if (wide > 0) found.push(`scrolls sideways by ${wide}`);
        // The page clips what is too wide, so it would never scroll. Rows that scroll on their own are fine.
        for (const element of document.querySelectorAll<HTMLElement>("main *, header *")) {
          const { left, right, width } = element.getBoundingClientRect();
          if (width < 2 || (left >= -1 && right <= innerWidth + 1) || element.closest(".board, svg, [role=tablist]") || !element.checkVisibility()) continue;
          let frame = element.parentElement;
          while (frame && !/auto|scroll/.test(getComputedStyle(frame).overflowX)) frame = frame.parentElement;
          if (!frame) found.push(`${element.tagName} "${element.textContent?.slice(0, 30)}" is cut off at the edge`);
        }
        for (const link of document.querySelectorAll<HTMLElement>("main a")) {
          // Links inside a sentence are as high as its letters.
          if (link.closest(".board") || !link.checkVisibility() || link.closest("p")) continue;
          const { height } = link.getBoundingClientRect();
          if (height && height < 23.5) found.push(`link "${link.textContent}" is ${Math.round(height)} high`);
        }
        for (const element of document.querySelectorAll<HTMLElement>("button, select, summary, [role=tab], nav a, input, textarea")) {
          const box = element.getBoundingClientRect();
          if (!box.width || !element.checkVisibility()) continue;
          const name = element.getAttribute("aria-label") ?? (element.textContent?.trim() || element.id);
          // A label around a hidden box is what people press.
          const target = element.closest("label")?.getBoundingClientRect() ?? box;
          if (target.height < 43.5 && !element.classList.contains("sr-only")) found.push(`${name} is ${Math.round(target.height)} high`);
          if (element.matches("input:not([type=checkbox], [type=radio]), select, textarea") && parseFloat(getComputedStyle(element).fontSize) < 16) found.push(`${name} has small letters`);
        }
        return found;
      });
      expect.soft(problems, path).toEqual([]);
    }
  });
}

test("dragging and pinching only slide the finished picture", async ({ page }) => {
  await page.goto("/");
  await expect(page.locator(".tile").first()).toBeVisible();
  const touch = await fingers(page);
  // Drawing the board again during a drag is what makes phones stutter.
  await page.evaluate(() => {
    const svg = document.querySelector(".board .layer > svg")!;
    Object.assign(window, { drawings: 0 });
    new MutationObserver((changes) => ((window as unknown as { drawings: number }).drawings += changes.length)).observe(svg, { subtree: true, childList: true, attributes: true, attributeFilter: ["transform", "d"] });
  });
  const place = () => page.locator(".board .layer > svg").evaluate((svg) => svg.querySelector(".tile")!.getBoundingClientRect().x);
  const before = await place();
  await touch([[200, 400]], [[260, 420]]);
  expect(await place()).toBeGreaterThan(before + 40);
  // One drawing at the end, for the new place.
  expect(await page.evaluate(() => (window as unknown as { drawings: number }).drawings)).toBeLessThan(400);

  const width = () => page.locator('[data-slug="bazaar"]').evaluate((tile) => tile.getBoundingClientRect().width);
  const narrow = await width();
  await touch([[180, 400], [230, 400]], [[100, 400], [310, 400]]);
  expect(await width()).toBeGreaterThan(narrow * 2);
});

test("the sheet follows the finger up, down and away", async ({ page }) => {
  await page.goto("/");
  const panel = await findPlace(page, "Bazaar");
  const touch = await fingers(page);
  // A height read while the sheet still slides is a few pixels off.
  const top = async () => {
    await panel.evaluate((sheet) => Promise.all(sheet.getAnimations().map((slide) => slide.finished)));
    return (await panel.boundingBox())!.y;
  };
  await expect.poll(async () => Math.round(await top())).toBeLessThan(420);
  const half = await top();
  await touch([[200, half + 14]], [[200, half - 260]]);
  await expect.poll(top).toBeLessThan(half - 200);
  await touch([[200, (await top()) + 14]], [[200, half + 20]]);
  await expect.poll(async () => Math.abs((await top()) - half)).toBeLessThan(4);
  await touch([[200, half + 14]], [[200, half + 330]]);
  await expect(panel).toHaveCount(0);
  await expect(page).toHaveURL(/\/tehran$/);
});

test("the bottom bar never hides what the keyboard reaches", async ({ page }) => {
  await page.goto("/help");
  const bar = page.getByRole("navigation", { name: "Main pages" });
  const links = page.getByRole("contentinfo").getByRole("link");
  for (const link of await links.all()) {
    // The page can still grow while its letters load, so this may need another try.
    await expect(async () => {
      await link.blur();
      await link.focus();
      const [box, edge] = [(await link.boundingBox())!, (await bar.boundingBox())!];
      expect(box.y + box.height).toBeLessThanOrEqual(edge.y);
    }).toPass({ timeout: 5000 });
  }
});

test("the bottom bar opens the main pages", async ({ page }) => {
  await page.goto("/");
  const bar = page.getByRole("navigation", { name: "Main pages" });
  await bar.getByRole("link", { name: "Areas" }).tap();
  await expect(page).toHaveURL(/\/neighborhoods$/);
  await bar.getByRole("link", { name: "Cities" }).tap();
  await expect(page).toHaveURL(/\/cities$/);
  await bar.getByRole("link", { name: "Map" }).tap();
  await expect(page.locator(".tile").first()).toBeVisible();
});

test("the site can be added to the home screen", async ({ page, request }) => {
  await page.goto("/");
  const href = await page.locator('link[rel="manifest"]').getAttribute("href");
  const manifest = await (await request.get(href!)).json();
  expect(manifest.display).toBe("standalone");
  for (const icon of manifest.icons) expect((await request.get(icon.src)).ok()).toBe(true);
});
