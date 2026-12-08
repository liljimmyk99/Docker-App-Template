/**
 * M0 smoke gate: the whole stack works through the real proxy config.
 *   - the page loads and talks to the API (web → Caddy → api → SQLite)
 *   - /healthz answers
 *   - every response carries the security headers from deploy/template-app.caddy
 *   - the page has no accessibility violations axe can find
 *   - the phone layout works (@phone runs on an iPhone-sized viewport)
 */
import AxeBuilder from "@axe-core/playwright";
import { expect, test } from "@playwright/test";
import { HSTS_URL } from "../support/stack.ts";

test("the page loads and reaches the API", async ({ page }) => {
  await page.goto("/");
  await expect(page.getByRole("heading", { level: 1 })).toBeVisible();
  await expect(page.getByTestId("ping-result")).toHaveText("Hello, world!");
});

test("/healthz reports ok", async ({ request }) => {
  const res = await request.get("/healthz");
  expect(res.status()).toBe(200);
  expect(await res.json()).toMatchObject({ status: "ok" });
  expect(res.headers()["cache-control"]).toBe("no-store");
});

test("security headers are sent", async ({ request }) => {
  const h = (await request.get("/")).headers();
  expect(h["content-security-policy"]).toContain("default-src 'self'");
  expect(h["content-security-policy"]).toContain("frame-ancestors 'none'");
  expect(h["x-frame-options"]).toBe("DENY");
  expect(h["x-content-type-options"]).toBe("nosniff");
  expect(h["referrer-policy"]).toBe("strict-origin-when-cross-origin");
  expect(h["server"]).toBeUndefined();
  // HSTS is not sent for localhost (browsers would apply it to every local port)…
  expect(h["strict-transport-security"]).toBeUndefined();
});

test("HSTS is sent for a real hostname", async ({ request }) => {
  const h = (await request.get(HSTS_URL)).headers();
  expect(h["strict-transport-security"]).toContain("max-age=31536000");
});

test("no axe accessibility violations", async ({ page }) => {
  await page.goto("/");
  await expect(page.getByTestId("ping-result")).toHaveText("Hello, world!");
  const results = await new AxeBuilder({ page }).analyze();
  expect(results.violations).toEqual([]);
});

test("works on a phone @phone", async ({ page }) => {
  await page.goto("/");
  await page.getByLabel("Name").fill("Phone");
  await page.getByRole("button", { name: "Ping" }).tap();
  await expect(page.getByTestId("ping-result")).toHaveText("Hello, Phone!");
});
