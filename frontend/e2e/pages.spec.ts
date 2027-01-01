import AxeBuilder from "@axe-core/playwright";
import type { Page } from "@playwright/test";
import { shared } from "../src/components/messages";
import { pictures } from "../src/sample/pictures";
import { expect, test } from "./site";

/** In both languages. */
const write = /^(Write a review|نوشتن نقد)$/;

/** Every page, with the account that sees the most of it, and windows that open on it. */
const pages: { path: string; as?: string; open?: (page: Page) => Promise<void> }[] = [
  { path: "/" },
  { path: "/tehran?place=bazaar" },
  { path: "/tehran?place=punak" },
  { path: "/tehran?place=bazaar", as: "neda", open: (page) => page.getByRole("tab").nth(1).click() },
  {
    path: "/tehran?place=bazaar",
    as: "neda",
    open: async (page) => {
      await page.getByRole("button", { name: write }).click();
      await page.getByRole("dialog").getByRole("radio").nth(2).check({ force: true });
      await page.getByRole("dialog").locator("input[type=file]").setInputFiles([{ name: "a.jpg", mimeType: "image/jpeg", buffer: Buffer.from(pictures.park, "base64") }, { name: "b.txt", mimeType: "image/png", buffer: Buffer.from("no picture") }]);
      await expect(page.getByRole("dialog").getByRole("alert")).toBeVisible();
      await expect(page.getByRole("dialog").getByRole("img")).toBeVisible();
    },
  },
  {
    path: "/tehran?place=bazaar&aspect=phone",
    open: async (page) => {
      await page.locator("summary").click();
      await expect(page.getByRole("article")).toHaveCount(3);
    },
  },
  { path: "/tehran?place=jahad" },
  {
    path: "/tehran?place=bazaar",
    open: async (page) => {
      await page.getByRole("article").getByRole("button").filter({ has: page.locator("img") }).first().click();
      await expect(page.getByRole("dialog").getByRole("img")).toBeVisible();
    },
  },
  { path: "/tehran", as: "admin", open: (page) => page.getByRole("button", { pressed: false }).nth(1).click() },
  { path: "/hamedan" },
  { path: "/hamedan?place=hegmataneh", as: "neda" },
  { path: "/shiraz" },
  { path: "/shiraz?place=ghasr-e-abu-nasr", as: "neda" },
  { path: "/posts/1000", open: (page) => page.getByRole("article").first().getByRole("button").first().click() },
  { path: "/account" },
  { path: "/admin" },
  { path: "/login" },
  { path: "/register", open: (page) => page.locator("form:not([role=search]) button[type=submit]").click() },
  { path: "/forgot-password" },
  { path: "/reset-password?token=sample-token" },
  { path: "/verify-email?token=sample-token" },
  { path: "/cities" },
  { path: "/neighborhoods" },
  { path: "/posts/1000" },
  { path: "/notifications", as: "neda" },
  { path: "/cats" },
  { path: "/cats", open: (page) => page.locator("form:not([role=search]) button[type=submit]").click() },
  { path: "/cats/friends" },
  { path: "/account?tab=replies", as: "neda" },
  { path: "/account?tab=cats", as: "neda" },
  { path: "/account?tab=cats", as: "neda", open: (page) => page.getByRole("tabpanel").getByRole("button").nth(1).click() },
  { path: "/admin/cats", as: "owner" },
  { path: "/admin/cats?tab=donations", as: "owner" },
  { path: "/admin/cats?tab=prices", as: "owner" },
  { path: "/admin/cats?tab=donations", as: "owner", open: async (page) => {
    await page.getByRole("row").nth(1).getByRole("link").click();
    await expect(page).toHaveURL(/donations\/\d+$/);
    await expect(page.getByRole("listitem").first()).toBeVisible();
  } },
  { path: "/admin/posts", as: "owner" },
  { path: "/tehran?place=bazaar", open: async (page) => {
    await page.getByRole("tab").nth(1).click();
    await page.locator("section button:has(.cat-art)").first().click();
  } },
  { path: "/cats/give", as: "neda" },
  { path: "/cats/pay/404", as: "neda" },
  {
    path: "/cats/give",
    as: "neda",
    open: async (page) => {
      await page.locator("form:not([role=search]) button[type=submit]").click();
      await expect(page).toHaveURL(/\/cats\/pay\//);
      await expect(page.getByRole("main").getByRole("button")).toHaveCount(3);
    },
  },
  { path: "/about" },
  { path: "/offline" },
  { path: "/help" },
  { path: "/rules" },
  { path: "/privacy" },
  { path: "/terms" },
  { path: "/nowhere" },
  { path: "/users/4" },
  { path: "/account", as: "mina" },
  { path: "/account", as: "kian" },
  { path: "/account/settings", as: "neda", open: (page) => page.getByRole("main").getByRole("button").last().click() },
  { path: "/admin", as: "neda" },
  { path: "/admin", as: "owner" },
  { path: "/admin/neighborhoods", as: "owner" },
  { path: "/admin/neighborhoods", as: "owner", open: (page) => page.locator("header button").last().click() },
  { path: "/admin/cities", as: "owner", open: (page) => page.locator("header button").last().click() },
  { path: "/admin/reports", as: "owner" },
  { path: "/admin/users", as: "owner" },
  { path: "/admin/team", as: "owner" },
  { path: "/admin/safety", as: "owner" },
  { path: "/admin/settings", as: "owner" },
];

for (const locale of ["en", "fa"] as const) {
  for (const [i, { path, as = "guest", open }] of pages.entries()) {
    test(`${locale} ${i + 1} ${path} as ${as}${open ? ", opened" : ""}`, async ({ page, logIn, speak }) => {
      await speak(locale);
      if (as !== "guest") await logIn(as);
      // Moving things would make the colours that the check reads depend on the moment.
      await page.emulateMedia({ reducedMotion: "reduce" });
      await page.goto(path);
      await expect(page.locator("main, [role=main]").first()).toBeVisible();
      await expect(page.getByText(shared[locale].loading)).toHaveCount(0);
      await open?.(page);
      await expect(page.locator("html")).toHaveAttribute("dir", locale === "en" ? "ltr" : "rtl");

      // The bar stays in view while the page scrolls under it. What it covers depends only on the scroll position.
      await page.addStyleTag({ content: ".tab-bar { position: static !important; }" });

      const { violations } = await new AxeBuilder({ page }).withTags(["wcag2a", "wcag2aa", "wcag21a", "wcag21aa", "wcag22aa"]).analyze();
      // A cat stands where its neighbourhood is, so a panel or another cat may cover a part of it. WCAG 2.5.8 allows that on maps,
      // and the panel of the neighbourhood lists the same cats as large buttons.
      const problems = violations
        .map((rule) => (rule.id === "target-size" ? { ...rule, nodes: rule.nodes.filter((node) => !node.html.includes('class="living-cat"')) } : rule))
        .filter((rule) => rule.nodes.length);
      expect.soft(problems.map(({ id, nodes }) => ({ id, where: nodes.slice(0, 4).map((node) => `${node.target.join(" ")} ${node.any[0]?.message ?? ""}`) }))).toEqual([]);
      expect.soft(await page.locator("h1").count(), "main headings").toBe(1);
      expect.soft(await page.title()).toMatch(/SafeStep/);
      expect.soft(await page.evaluate(() => document.documentElement.scrollWidth - document.documentElement.clientWidth)).toBeLessThanOrEqual(0);
    });
  }
}
