import { test, expect } from "@playwright/test";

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
  await expect(page.getByRole("heading", { level: 1 })).toBeVisible();
});

test("lessons library shelf", async ({ page }) => {
  await page.goto("/lessons");
  await expect(page.getByRole("heading", { name: /GGBC Library/i })).toBeVisible();
  await expect(page.locator(".bible-shelf__board").first()).toBeVisible();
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