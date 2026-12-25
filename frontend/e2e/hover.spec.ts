import { expect, test } from "./site";

test.beforeEach(({}, info) => test.skip(info.project.name === "phone", "A finger does not hover"));

for (const [language, name, closed] of [["en", "Tajrish", "Not open yet"], ["fa", "تجریش", "هنوز باز نشده"]] as const) {
  test(`every place shows its name under the mouse, inside the map (${language})`, async ({ page, speak }) => {
    await speak(language);
    await page.goto("/tehran");
    const map = page.locator(".board");
    const tag = page.locator(".place-tag");
    const at = (slug: string) =>
      page.locator(`[data-slug="${slug}"] .face`).evaluate((face: SVGPathElement) => {
        // A point that is really on the shape, and that nothing covers.
        const box = face.getBoundingClientRect();
        for (let i = 1; i < 400; i++) {
          const [x, y] = [box.left + box.width * ((i * 0.618) % 1), box.top + (box.height * i) / 400];
          if (document.elementFromPoint(x, y) === face) return [x, y];
        }
        return null;
      });
    await expect(page.locator('[data-slug="tajrish"]')).toBeVisible();
    await page.mouse.move(...((await at("tajrish")) as [number, number]));
    await expect(tag).toContainText(name);
    await page.mouse.move(...((await at("punak")) as [number, number]));
    await expect(tag).toContainText(closed);

    const frame = (await map.boundingBox())!;
    const slugs = await page.locator(".tile").evaluateAll((all) => all.map((one) => (one as SVGGElement).dataset.slug!).filter((_, i) => i % 24 === 0));
    for (const slug of slugs) {
      const spot = await at(slug);
      if (!spot) continue;
      await page.mouse.move(...(spot as [number, number]));
      const box = (await tag.boundingBox())!;
      expect(box.x, slug).toBeGreaterThanOrEqual(frame.x);
      expect(box.x + box.width, slug).toBeLessThanOrEqual(frame.x + frame.width + 1);
      expect(box.y, slug).toBeGreaterThanOrEqual(frame.y);
      expect(box.y + box.height, slug).toBeLessThanOrEqual(frame.y + frame.height + 1);
    }
  });
}

test("the name goes away while the map moves, and follows the keyboard", async ({ page }) => {
  await page.goto("/tehran");
  const open = page.locator(".tile[role=button]").first();
  await open.focus();
  await page.keyboard.press("Tab");
  await expect(page.locator(".place-tag")).toBeVisible();
  const { x, y, width, height } = (await page.locator(".board").boundingBox())!;
  await page.mouse.move(x + width / 2, y + height / 2);
  await expect(page.locator(".place-tag")).toBeVisible();
  await page.mouse.down();
  await page.mouse.move(x + width / 2 + 60, y + height / 2 + 30, { steps: 4 });
  await expect(page.locator(".place-tag")).toBeHidden();
  await page.mouse.up();
});
