import { expect, test } from "./site";

test("search hints and filters fit the smallest phones", async ({ page, speak }) => {
  await page.setViewportSize({ width: 320, height: 640 });
  for (const language of ["en", "fa"] as const) {
    await speak(language);
    for (const path of ["/tehran", "/neighborhoods", "/cats", "/cats/friends"]) {
      await page.goto(path);
      await expect(page.getByRole("searchbox").or(page.getByRole("combobox")).first()).toBeVisible();
      await page.waitForLoadState("networkidle");
      const cut = await page.locator("input[type=search]").evaluateAll((fields) =>
        (fields as HTMLInputElement[]).filter((field) => {
          const style = getComputedStyle(field);
          const pen = document.createElement("canvas").getContext("2d")!;
          pen.font = `${style.fontSize} ${style.fontFamily}`;
          return pen.measureText(field.placeholder).width > field.clientWidth - parseFloat(style.paddingInlineStart) - parseFloat(style.paddingInlineEnd);
        }).map((field) => field.placeholder),
      );
      expect(cut, `${language} ${path}`).toEqual([]);
    }
  }
  await page.goto("/neighborhoods");
  // Side by side where both fit. On the narrowest phones each has its own line, so that no words are cut.
  await page.setViewportSize({ width: 360, height: 740 });
  const [district, sort] = await page.locator("main select").evaluateAll((fields) => fields.map((field) => field.getBoundingClientRect().top));
  expect(district).toBe(sort);
  await page.setViewportSize({ width: 320, height: 568 });
  // The page clips what is too wide, so a list has to be measured itself.
  const edges = await page.locator("main li").evaluateAll((rows) => rows.map((row) => Math.round(row.getBoundingClientRect().right)));
  expect(Math.max(...edges)).toBeLessThanOrEqual(320);
});

test("text in a review survives a wrong press", async ({ page, logIn }) => {
  await logIn("neda");
  await page.goto("/tehran?place=bazaar");
  await page.getByRole("tab", { name: "Reviews and posts" }).click();
  await page.getByRole("button", { name: "Write" }).first().click();
  const dialog = page.getByRole("dialog");
  await dialog.getByLabel("Title").fill("Best saffron in town");
  await page.keyboard.press("Escape");
  await page.getByRole("button", { name: "Keep writing" }).click();
  await expect(dialog.getByLabel("Title")).toHaveValue("Best saffron in town");
  await dialog.getByRole("button", { name: "Close" }).click();
  await page.getByRole("button", { name: "Throw it away" }).click();
  await expect(dialog).toHaveCount(0);
});
