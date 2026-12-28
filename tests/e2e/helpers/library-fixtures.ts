import { expect, type Page } from "@playwright/test";

const adminEmail = process.env.E2E_ADMIN_EMAIL || "pastor@example.com";
const adminPassword = process.env.E2E_ADMIN_PASSWORD || "changeme123";

/** Minimal published lessons so mobile book stacks render (count > 0). */
export const libraryFixtureLessons = [
  { title: "E2E Library Genesis", slug: "e2e-library-genesis", bibleBook: "GENESIS" },
  { title: "E2E Library Romans", slug: "e2e-library-romans", bibleBook: "ROMANS" },
] as const;

export async function adminSignIn(page: Page): Promise<void> {
  await page.goto("/admin/login");
  await page.getByLabel("Email").fill(adminEmail);
  await page.locator("#password").fill(adminPassword);
  await page.getByRole("button", { name: "Sign in" }).click();
  await expect(page).toHaveURL(/\/admin$/);
}

async function createDraftLesson(
  page: Page,
  lesson: (typeof libraryFixtureLessons)[number],
): Promise<void> {
  await page.goto("/admin/lessons/new");
  await page.locator("#title").fill(lesson.title);
  await page.locator("#slug").fill(lesson.slug);
  await page.locator("#bible_book").fill(lesson.bibleBook);
  await page.locator("#source_type").selectOption("GDRIVE_LINK");
  await page.locator("#gdrive_url").fill("https://drive.google.com/file/d/e2e-library-fixture/view");
  await page.getByRole("button", { name: "Create Lesson" }).click();
  await expect(page).toHaveURL(/\/admin\/lessons/);
}

async function publishLessonOnKanban(page: Page, title: string): Promise<void> {
  await page.goto("/admin/lessons?view=kanban");
  const card = page.locator(".kanban__card").filter({ hasText: title });
  await expect(card).toBeVisible();
  await card.getByRole("button", { name: /Move/i }).click();
  await expect(page).toHaveURL(/\/admin\/lessons/);
}

/**
 * Seeds published lessons via the admin UI when the public library is empty.
 * Safe to call multiple times (skips when lessons already exist).
 */
export async function ensureLibraryFixtureLessons(page: Page): Promise<void> {
  await page.goto("/lessons");
  const meta = page.locator(".library-header__meta");
  await expect(meta).toBeVisible();
  const metaText = (await meta.innerText()).replace(/\s+/g, " ");
  if (!/\b0 lessons\b/.test(metaText)) {
    return;
  }

  await adminSignIn(page);
  for (const lesson of libraryFixtureLessons) {
    await createDraftLesson(page, lesson);
    await publishLessonOnKanban(page, lesson.title);
  }
}