import { test, expect } from "@playwright/test";
import { ensureLibraryFixtureLessons } from "./helpers/library-fixtures";

const consoleErrors: string[] = [];

test.beforeEach(async ({ page }) => {
  consoleErrors.length = 0;
  page.on("console", (msg) => {
    if (msg.type() === "error") {
      consoleErrors.push(msg.text());
    }
  });
  page.on("pageerror", (err) => {
    consoleErrors.push(err.message);
  });
});

test.afterEach(() => {
  expect(consoleErrors, `Console errors: ${consoleErrors.join("; ")}`).toEqual([]);
});

test("home loads with story hero", async ({ page }) => {
  await page.goto("/");
  await expect(page.locator(".hero--story")).toBeVisible();
  await expect(page.getByRole("heading", { level: 1 })).toHaveText(/All are welcome at His kingdom/i);
});

async function expectFallbackImageLoaded(page: import("@playwright/test").Page, selector: string) {
  const img = page.locator(selector).first();
  await img.scrollIntoViewIfNeeded();
  await expect(img, selector).toBeVisible();
  await page.waitForFunction(
    (sel) => {
      const el = document.querySelector(sel) as HTMLImageElement | null;
      return Boolean(el && el.complete && el.naturalWidth > 0);
    },
    selector,
    { timeout: 10_000 },
  );
}

test("homepage fallback illustrations load", async ({ page }) => {
  await page.goto("/");
  await page.waitForLoadState("networkidle");

  const fallbackSelectors = [
    'img[src="/static/img/fallbacks/peek-who-we-are.jpg"]',
    'img[src="/static/img/fallbacks/peek-ministry.jpg"]',
    'img[src="/static/img/fallbacks/peek-lessons.jpg"]',
    'img[src="/static/img/fallbacks/ministry-fellowship.jpg"]',
    'img[src="/static/img/fallbacks/gallery-sunday-worship.jpg"]',
    'img[src="/static/img/fallbacks/gallery-outreach.jpg"]',
    'img[src="/static/img/fallbacks/pastor-portrait.jpg"]',
    'img[src="/static/img/fallbacks/connect-welcome.jpg"]',
  ];

  for (const sel of fallbackSelectors) {
    await expectFallbackImageLoaded(page, sel);
  }

  await expect(page.locator(".hero-stats")).toHaveCount(0);
  await expect(page.locator(".gallery-fallback__grid")).toBeVisible();
});

test("homepage sections are visible and populated", async ({ page }) => {
  await page.goto("/");
  await page.waitForLoadState("networkidle");

  const checks: { selector: string; minChars?: number }[] = [
    { selector: ".service-times", minChars: 5 },
    { selector: "#about", minChars: 40 },
    { selector: "#gallery", minChars: 5 },
    { selector: "#pastor", minChars: 20 },
    { selector: "#connect", minChars: 10 },
  ];

  const ministries = page.locator("#ministries");
  if ((await ministries.count()) > 0) {
    checks.splice(2, 0, { selector: "#ministries", minChars: 20 });
  }

  for (const { selector, minChars = 10 } of checks) {
    const el = page.locator(selector).first();
    await expect(el, `missing ${selector}`).toBeVisible();
    const opacity = await el.evaluate((node) => parseFloat(getComputedStyle(node).opacity));
    expect(opacity, `opacity for ${selector}`).toBeGreaterThanOrEqual(0.99);
    const text = (await el.innerText()).replace(/\s+/g, " ").trim();
    expect(text.length, `text length for ${selector}`).toBeGreaterThanOrEqual(minChars);
  }
});

test("lessons library shelf", async ({ page, viewport }) => {
  await ensureLibraryFixtureLessons(page);
  await page.goto("/lessons");
  await expect(page.getByRole("heading", { name: /GGBC Library/i })).toBeVisible();
  const isMobile = (viewport?.width ?? 1440) <= 640;
  if (isMobile) {
    await expect(page.locator(".bible-shelf__stack").first()).toBeVisible();
    await expect(page.locator(".book-stack").first()).toBeVisible();
    await expect(page.locator(".bible-shelf__board--spines").first()).toBeHidden();
  } else {
    await expect(page.locator(".bible-shelf__board--spines").first()).toBeVisible();
    await expect(page.locator(".bible-shelf__stack").first()).toBeHidden();
  }
});

test("calendar agenda and month toggle", async ({ page }) => {
  await page.goto("/calendar");
  await expect(page.getByRole("heading", { name: /Church Calendar/i })).toBeVisible();
  await page.getByRole("tab", { name: "Month" }).click();
  await expect(page.locator(".calendar__grid")).toBeVisible();
  await page.getByRole("tab", { name: "Agenda" }).click();
  await expect(page.locator(".calendar-agenda-list")).toBeVisible();
});

test("admin login password-only", async ({ page }) => {
  await page.goto("/admin/login");
  await expect(page.getByLabel("Email")).toBeVisible();
  await expect(page.locator("#password")).toBeVisible();
  await expect(page.getByRole("button", { name: "Sign in" })).toBeVisible();
  await page.locator("#admin-password-toggle").click();
  await expect(page.locator("#password")).toHaveAttribute("type", "text");
});

test("anon upload unlock step", async ({ page }) => {
  await page.goto("/anon/upload");
  await expect(page.locator(".anon-kiosk")).toBeVisible();
  await expect(page.locator("#password")).toBeVisible();
});

test("admin login sign in", async ({ page }) => {
  await page.goto("/admin/login");
  await page.getByLabel("Email").fill("pastor@example.com");
  await page.locator("#password").fill("changeme123");
  await page.getByRole("button", { name: "Sign in" }).click();
  await expect(page).toHaveURL(/\/admin$/);
});

test("anon upload password flow", async ({ page }) => {
  await page.goto("/anon/upload");
  await page.locator("#password").fill("changeme");
  await page.getByRole("button", { name: "Continue to upload" }).click();
  await expect(page.getByRole("heading", { name: "Upload material" })).toBeVisible();
});