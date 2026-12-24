import { test } from "@playwright/test";
import * as fs from "fs";
import * as path from "path";

const outDir = process.env.GGBC_SCREENSHOT_DIR || "/opt/cursor/artifacts/ggbc-design1-impl";

const pages = [
  { name: "home", path: "/" },
  { name: "lessons", path: "/lessons" },
  { name: "calendar", path: "/calendar" },
  { name: "anon-upload", path: "/anon/upload" },
  { name: "admin-login", path: "/admin/login" },
];

test.beforeAll(() => {
  fs.mkdirSync(outDir, { recursive: true });
});

for (const p of pages) {
  async function primeLazyImages(page: import("@playwright/test").Page) {
    await page.evaluate(async () => {
      const step = window.innerHeight * 0.85;
      for (let y = 0; y <= document.body.scrollHeight; y += step) {
        window.scrollTo(0, y);
        await new Promise((r) => setTimeout(r, 80));
      }
      window.scrollTo(0, 0);
    });
    await page.waitForFunction(() => {
      const imgs = Array.from(document.querySelectorAll("img[src*='/static/img/fallbacks/']"));
      return imgs.every((img) => (img as HTMLImageElement).complete && (img as HTMLImageElement).naturalWidth > 0);
    });
    await page.evaluate(() => window.scrollTo(0, 0));
    await page.waitForTimeout(300);
  }

  test(`screenshot ${p.name} @desktop`, async ({ page }, testInfo) => {
    test.skip(testInfo.project.name !== "desktop");
    await page.setViewportSize({ width: 1440, height: 900 });
    await page.goto(p.path);
    await page.waitForLoadState("networkidle");
    if (p.name === "home") {
      await primeLazyImages(page);
    }
    await page.screenshot({ path: path.join(outDir, `${p.name}-desktop.png`), fullPage: true });
  });

  test(`screenshot ${p.name} @mobile`, async ({ page }, testInfo) => {
    test.skip(testInfo.project.name !== "mobile");
    await page.setViewportSize({ width: 390, height: 844 });
    await page.goto(p.path);
    await page.waitForLoadState("networkidle");
    if (p.name === "home") {
      await primeLazyImages(page);
    }
    await page.screenshot({ path: path.join(outDir, `${p.name}-mobile.png`), fullPage: true });
  });
}