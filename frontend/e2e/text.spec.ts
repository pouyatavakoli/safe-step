import { expect, test } from "./site";

test.beforeEach(({}, info) => test.skip(info.project.name === "phone", "Sets its own sizes"));

const site = ["/tehran?place=bazaar", "/tehran?place=punak", "/neighborhoods", "/cities", "/cats", "/cats/give", "/cats/friends", "/posts/1000", "/users/4", "/help", "/about", "/account", "/account?tab=cats", "/account?tab=replies", "/account/settings", "/notifications"];
const admin = ["", "/neighborhoods", "/cities", "/reports", "/posts", "/users", "/team", "/safety", "/cats", "/settings"].map((path) => `/admin${path}`);
const sizes = [[320, 640], [390, 844], [768, 1024], [1024, 768], [1440, 900]] as const;

for (const language of ["en", "fa"] as const) {
  for (const [part, paths, person] of [["site", site, "neda"], ["admin area", admin, "owner"]] as const) {
    test(`no words are cut or covered in the ${part} (${language})`, async ({ page, logIn, speak }) => {
      test.slow();
      await page.emulateMedia({ reducedMotion: "reduce" });
      await logIn(person);
      await speak(language);
      for (const path of paths) {
        await page.goto(path);
        await page.waitForLoadState("networkidle");
        for (const [width, height] of sizes) {
          await page.setViewportSize({ width, height });
          await page.waitForTimeout(120);
          const problems = await page.evaluate(() => {
            const found = new Set<string>();
            type Word = { left: number; right: number; top: number; bottom: number; text: string; of: Element; floats: boolean };
            const words: Word[] = [];
            const floats = (element: Element | null): boolean => element !== null && (["fixed", "sticky"].includes(getComputedStyle(element).position) || floats(element.parentElement));
            const texts = document.createTreeWalker(document.body, NodeFilter.SHOW_TEXT);
            for (let node = texts.nextNode(); node; node = texts.nextNode()) {
              const text = node.textContent!.trim().slice(0, 30);
              const of = node.parentElement!;
              // Words for screen readers are squeezed into a point.
              if (!text || of.closest(".board, script, style, .sr-only, option, [aria-hidden=true]") || !of.checkVisibility({ visibilityProperty: true }) || of.getBoundingClientRect().width < 2) continue;
              if (of.closest("thead") && getComputedStyle(of.closest("thead")!).position === "absolute") continue;
              const range = document.createRange();
              range.selectNodeContents(node);
              // Lines after the third of a long text are not shown.
              const end = of.closest("[class*=line-clamp]")?.getBoundingClientRect().bottom ?? Infinity;
              // Nor are the rows that a list with its own scroll bar has scrolled away.
              const box = of.closest("ul[class*=overflow-auto]")?.getBoundingClientRect();
              for (const { left, right, top, bottom, width } of range.getClientRects()) if (width > 2 && top < end - 3 && (!box || (bottom > box.top + 3 && top < box.bottom - 3))) words.push({ left, right, top: top + 3, bottom: Math.min(bottom, box?.bottom ?? Infinity) - 3, text, of, floats: floats(of) });
              if (getComputedStyle(of).textOverflow === "ellipsis" && of.scrollWidth > of.clientWidth + 1) found.add(`"${text}" is cut`);
            }
            const pen = document.createElement("canvas").getContext("2d")!;
            for (const select of document.querySelectorAll("select")) {
              const style = getComputedStyle(select);
              pen.font = style.font;
              const chosen = select.selectedOptions[0]?.text ?? "";
              if (select.checkVisibility() && pen.measureText(chosen).width > select.clientWidth - parseFloat(style.paddingLeft) - parseFloat(style.paddingRight) + 1) found.add(`the field cuts "${chosen}"`);
            }
            words.forEach((a, i) =>
              words.slice(i + 1).forEach((b) => {
                if (a.of === b.of || a.floats !== b.floats) return;
                if (Math.min(a.right, b.right) - Math.max(a.left, b.left) > 2 && Math.min(a.bottom, b.bottom) - Math.max(a.top, b.top) > 2) found.add(`"${a.text}" and "${b.text}" cover each other`);
              }),
            );
            return [...found];
          });
          expect.soft(problems, `${path} at ${width}`).toEqual([]);
        }
      }
    });
  }
}

test("a missing page has the usual frame once", async ({ page }) => {
  for (const path of ["/nowhere", "/no/such/page", "/posts/none"]) {
    await page.goto(path);
    await expect(page.getByRole("banner")).toHaveCount(1);
    await expect(page.getByRole("contentinfo")).toHaveCount(1);
    await expect(page.getByRole("heading", { level: 1 })).toHaveCount(1);
  }
});
