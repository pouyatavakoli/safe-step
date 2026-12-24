import { test as base, expect, type Page } from "@playwright/test";
import { samplePassword } from "../src/sample/data";

export { expect };

type Site = {
  /** Every test has its own data, so tests cannot disturb each other. */
  store: string;
  logIn: (name: string) => Promise<void>;
  /** Changes the language. English unless a test asks for Persian. */
  speak: (locale: "en" | "fa") => Promise<void>;
};

export const test = base.extend<Site>({
  store: [
    async ({ context, baseURL }, provide) => {
      const store = crypto.randomUUID();
      await context.addCookies([
        { name: "sample_store", value: store, url: baseURL! },
        { name: "locale", value: "en", url: baseURL! },
      ]);
      await provide(store);
    },
    { auto: true },
  ],
  // A page that throws or logs an error fails its test, even when it looks right.
  page: async ({ page }, provide) => {
    const problems: string[] = [];
    page.on("pageerror", (error) => problems.push(error.message));
    page.on("console", (message) => {
      // The browser logs answers such as 404 by itself. Tests check those where they matter.
      if (message.type() === "error" && !message.text().startsWith("Failed to load resource")) problems.push(message.text());
    });
    await provide(page);
    expect(problems).toEqual([]);
  },
  logIn: async ({ page }, provide) => {
    await provide(async (name) => {
      const answer = await page.request.post("/api/auth/login", { data: { email: `${name}@example.test`, password: samplePassword } });
      expect(answer.ok()).toBe(true);
    });
  },
  speak: async ({ context, baseURL }, provide) => {
    await provide((locale) => context.addCookies([{ name: "locale", value: locale, url: baseURL! }]));
  },
});

/** Opens a neighbourhood by searching for it, the way a visitor does. */
export async function findPlace(page: Page, name: string) {
  await page.getByRole("combobox", { name: "Search a neighbourhood" }).fill(name);
  await page.getByRole("option", { name: new RegExp(`^${name}`) }).first().click();
  const panel = page.getByRole("region", { name, exact: true });
  await expect(panel).toBeVisible();
  return panel;
}
