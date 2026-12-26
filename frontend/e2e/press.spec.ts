import type { Page } from "@playwright/test";
import { expect, test } from "./site";

const site = ["/tehran", "/tehran?place=bazaar", "/tehran?place=bazaar#posts", "/tehran?place=punak", "/neighborhoods", "/cities", "/cats", "/cats/give", "/cats/friends", "/posts/1000", "/users/4", "/help", "/about"];
const people = {
  guest: [...site, "/login", "/register", "/forgot-password", "/nothing-here", "/account"],
  neda: [...site, "/account", "/account?tab=cats", "/account?tab=replies", "/account?tab=ratings", "/account/settings", "/notifications"],
  owner: [...["", "/neighborhoods", "/cities", "/reports", "/posts", "/users", "/team", "/safety", "/cats", "/cats?tab=donations", "/settings"].map((path) => `/admin${path}`), "/tehran?place=bazaar", "/tehran?place=punak"],
};

/** The tab or view that is already open has nothing left to do. */
const controls = "button:visible:enabled:not(.board *, [role=tab], [role=switch], [aria-pressed=true]), [role=tab][aria-selected=false]:visible, [role=switch]:visible:enabled, summary:visible";

/** Every control once. Rows of a list have the same controls, so numbers in a name do not count. */
const namesOf = (page: Page) =>
  page.locator(controls).evaluateAll((all) => {
    const names = all.map((control) => (control.getAttribute("aria-label") || control.textContent || "").trim());
    return [...new Map(names.map((name) => [name.replace(/\d+/g, "#"), name])).values()].slice(0, 24);
  });

/** Everything a press can change: the address, the words, and the state of the controls. */
const stateOf = (page: Page) =>
  page.evaluate(() => {
    const states = [...document.querySelectorAll<HTMLInputElement>("[aria-pressed], [aria-expanded], [aria-checked], [aria-selected], input, select, textarea")];
    return [
      location.href,
      document.body.innerHTML.length,
      document.body.innerText,
      document.activeElement?.matches("input, textarea, select") && document.activeElement.id,
      document.querySelector<HTMLElement>(".layer")?.style.cssText,
      ...states.map((control) => [control.ariaPressed, control.ariaExpanded, control.ariaChecked, control.ariaSelected, control.value, control.checked].join()),
    ].join("|");
  });

for (const [person, paths] of Object.entries(people)) {
  for (const path of paths) {
    test(`every control does something for ${person} on ${path}`, async ({ page, logIn, speak }) => {
      test.slow();
      await page.emulateMedia({ reducedMotion: "reduce" });
      if (person !== "guest") await logIn(person);
      // Leaving a page, sharing, or asking for a download also counts.
      let answered = false;
      page.on("request", () => (answered = true));
      page.on("dialog", (dialog) => {
        answered = true;
        void dialog.dismiss();
      });
      const open = async () => {
        // One of the buttons changes the language.
        await speak("en");
        // An address that differs only after the # does not load again.
        await page.goto("about:blank");
        await page.goto(path);
        await page.waitForLoadState("networkidle");
        if (path.endsWith("#posts")) {
          await page.getByRole("tab", { name: "Reviews and posts" }).click();
          await expect(page.getByRole("article").first()).toBeVisible();
        }
      };
      await open();
      const names = await namesOf(page);
      expect(names.length).toBeGreaterThan(0);
      for (const name of names) {
        const at = await page.locator(controls).evaluateAll((all, name) => all.findIndex((control) => (control.getAttribute("aria-label") || control.textContent || "").trim() === name), name);
        // An earlier press may have settled it, such as the last open report.
        if (at < 0) continue;
        const before = await stateOf(page);
        answered = false;
        await page.locator(controls).nth(at).click({ timeout: 5000 });
        await expect.poll(async () => answered || (await stateOf(page).catch(() => "")) !== before, { message: `"${name}" does nothing`, timeout: 3000, intervals: [50, 100, 200] }).toBe(true);
        await open();
      }
    });
  }
}
