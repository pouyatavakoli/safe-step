// Makes the pictures that shared links show, from the real maps.
//   node scripts/share.mjs http://localhost:3000
// The site must run there with sample data. Run this again after a change to a map, or for a new city.
import { mkdirSync } from "node:fs";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";
import { chromium } from "@playwright/test";

const site = process.argv[2] ?? "http://localhost:3000";
const folder = join(dirname(fileURLToPath(import.meta.url)), "../public/share");
/** A new city needs a line here. */
const cities = {
  tehran: { en: "Tehran", fa: "تهران" },
  hamedan: { en: "Hamedan", fa: "همدان" },
  shiraz: { en: "Shiraz", fa: "شیراز" },
};
const lines = { en: "Know the neighbourhood before you go", fa: "پیش از رفتن، محله را بشناسید" };

// Scores change every day and a picture does not, so it shows none.
const style = `
  .site-header, header, nav, footer, .board ~ *, .board > :not(.layer):not(.credit), .tokens, .distance, [role="status"] { display: none !important; }
  :root { --head: 0px !important; --bar: 0px !important; }
  body { overflow: hidden; }
  .card-for-links { position: fixed; z-index: 99; inset-block: 0; inset-inline-start: 0; width: 470px; padding: 0 56px; background: #fff; display: flex; flex-direction: column; justify-content: center; }
  .card-for-links h2 { font-family: var(--font-display); font-weight: 400; font-size: 88px; line-height: 1.15; margin: 34px 0 12px; }
  .card-for-links p { font-size: 34px; line-height: 1.45; color: var(--color-muted); text-wrap: balance; }
  .card-for-links .logo { display: flex; align-items: center; gap: 14px; font-family: var(--font-display); font-size: 42px; }
  .card-for-links svg { width: 60px; height: 60px; }`;

mkdirSync(folder, { recursive: true });
const browser = await chromium.launch();
for (const [city, names] of Object.entries(cities)) {
  for (const [language, name] of Object.entries(names)) {
    const context = await browser.newContext({ viewport: { width: 1200, height: 630 }, reducedMotion: "reduce", serviceWorkers: "block" });
    await context.addCookies([{ name: "locale", value: language, url: site }]);
    const page = await context.newPage();
    await page.goto(`${site}/${city}`);
    await page.locator(".board .tile").first().waitFor();
    await page.evaluate(
      ([title, line, css]) => {
        const logo = document.querySelector('a[aria-label="SafeStep"] svg').outerHTML;
        document.head.append(Object.assign(document.createElement("style"), { textContent: css }));
        const card = Object.assign(document.createElement("div"), { className: "card-for-links" });
        card.innerHTML = `<div class="logo">${logo}<span dir="ltr">SafeStep</span></div><h2></h2><p></p>`;
        card.querySelector("h2").textContent = title;
        card.querySelector("p").textContent = line;
        document.body.append(card);
        // The map fills what is left, so the camera centres the city there.
        document.querySelector("main").style.marginInlineStart = "470px";
      },
      [name, lines[language], style],
    );
    await page.waitForTimeout(1200);
    await page.screenshot({ path: join(folder, `${city}-${language}.jpg`), type: "jpeg", quality: 84 });
    await context.close();
  }
}
await browser.close();
