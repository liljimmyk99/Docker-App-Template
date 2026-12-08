/**
 * Playwright config for the milestone testing gate (e2e/AGENTS.md).
 * global-setup builds and starts compose.yml; global-teardown removes it
 * (and its data) unless E2E_KEEP_STACK=1.
 *
 * Two projects: "desktop" runs every test not tagged @phone, "phone" runs the
 * ones tagged @phone on an iPhone-sized viewport with touch.
 */
import { defineConfig, devices } from "@playwright/test";
import { BASE_URL } from "./support/stack.ts";

export default defineConfig({
  testDir: "./tests",
  globalSetup: "./support/global-setup.ts",
  globalTeardown: "./support/global-teardown.ts",
  // One shared stack: run one test at a time.
  workers: 1,
  fullyParallel: false,
  // A stray test.only fails CI instead of silently skipping everything else.
  forbidOnly: !!process.env.CI,
  retries: 0,
  timeout: 60_000,
  expect: { timeout: 10_000 },
  reporter: process.env.CI ? [["list"], ["html", { open: "never" }]] : [["list"], ["html", { open: "on-failure" }]],
  use: {
    baseURL: BASE_URL,
    // Caddy's internal CA signs the local names.
    ignoreHTTPSErrors: true,
    trace: "retain-on-failure",
    screenshot: "only-on-failure",
  },
  projects: [
    { name: "desktop", use: { ...devices["Desktop Chrome"], viewport: { width: 1280, height: 800 } }, grepInvert: /@phone/ },
    {
      name: "phone",
      use: { ...devices["iPhone 15"], browserName: "chromium", defaultBrowserType: "chromium" },
      grep: /@phone/,
    },
  ],
});
