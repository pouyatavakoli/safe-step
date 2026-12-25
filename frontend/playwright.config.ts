import { defineConfig, devices } from "@playwright/test";

const port = Number(process.env.E2E_PORT ?? 3210);

/** Runs against the production build with the sample API. `npm run e2e` builds it first. */
export default defineConfig({
  testDir: "e2e",
  fullyParallel: true,
  forbidOnly: Boolean(process.env.CI),
  retries: process.env.CI ? 1 : 0,
  workers: 4,
  reporter: process.env.CI ? [["list"], ["html", { open: "never" }]] : "list",
  use: { baseURL: `http://localhost:${port}`, trace: "retain-on-failure", /* Only the tests of the installed app want it. */ serviceWorkers: "block" },
  projects: [
    { name: "desktop", use: { ...devices["Desktop Chrome"], viewport: { width: 1440, height: 900 } } },
    { name: "phone", use: devices["Pixel 7"] },
  ],
  webServer: {
    command: `npm run start -- -p ${port}`,
    env: { SAMPLE_API: "1" },
    port,
    reuseExistingServer: false,
  },
});
