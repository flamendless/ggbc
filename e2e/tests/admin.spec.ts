import { test, expect } from "@playwright/test";
import * as fs from "fs";
import * as path from "path";

const ART = "/opt/cursor/artifacts/ggbc-admin-design1";
const email = process.env.E2E_ADMIN_EMAIL || "admin@example.com";
const password = process.env.E2E_ADMIN_PASSWORD || "changeme123";

const adminRoutes = [
  ["/admin/login", "01-login"],
  ["/admin", "02-dashboard"],
  ["/admin/lessons", "03-lessons"],
  ["/admin/content", "04-content"],
  ["/admin/settings", "05-settings"],
  ["/admin/schedules", "06-schedules"],
  ["/admin/calendar-events", "07-calendar-events"],
  ["/admin/ministries", "08-ministries"],
  ["/admin/showcase", "09-showcase"],
  ["/admin/users", "10-users"],
  ["/admin/audit-logs", "11-audit-logs"],
  ["/admin/downloads", "12-downloads"],
];

test.beforeAll(() => {
  fs.mkdirSync(ART, { recursive: true });
});

test("admin portal smoke", async ({ page }) => {
  const errors: string[] = [];
  page.on("console", (msg) => {
    if (msg.type() === "error") errors.push(msg.text());
  });
  page.on("pageerror", (err) => errors.push(String(err)));

  await page.goto("/admin/login");
  await expect(page.locator("h1")).toContainText("Admin Sign In");
  await page.fill('input[name="email"]', email);
  await page.fill('input[name="password"]', password);
  await page.click('button[type="submit"]');
  await page.waitForURL("**/admin");

  for (const [route, name] of adminRoutes.slice(1)) {
    const res = await page.goto(route);
    expect(res?.status(), route).toBe(200);
    await page.screenshot({ path: path.join(ART, `${name}-desktop.png`), fullPage: true });

    if (route === "/admin/settings") {
      await page.click('.tabs__tab[data-tab-target="pastor"]');
      await expect(page.locator('[data-tab-panel="pastor"]')).toBeVisible();
    }
    if (route === "/admin/content") {
      const link = page.locator(".cms-nav__item").first();
      if (await link.count()) {
        await link.click();
        await page.waitForLoadState("networkidle");
      }
    }
  }

  await page.setViewportSize({ width: 390, height: 844 });
  await page.goto("/admin");
  await page.click("#admin-menu-btn");
  await expect(page.locator("#admin-sidebar.is-open")).toBeVisible();
  await page.screenshot({ path: path.join(ART, "13-dashboard-mobile.png"), fullPage: true });

  const cspViolations = errors.filter((e) => /Content Security Policy/i.test(e));
  expect(cspViolations, `CSP console errors: ${cspViolations.join("; ")}`).toEqual([]);
});