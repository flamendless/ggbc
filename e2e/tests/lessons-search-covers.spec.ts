import { test, expect } from "@playwright/test";

/** Scroll the page so lazy lesson covers below the fold can mount. */
async function scrollThroughResults(page: import("@playwright/test").Page) {
	await page.evaluate(async () => {
		const sleep = (ms: number) => new Promise((r) => setTimeout(r, ms));
		const step = Math.max(240, Math.floor(window.innerHeight * 0.85));
		const maxY = document.documentElement.scrollHeight;
		for (let y = 0; y <= maxY; y += step) {
			window.scrollTo(0, y);
			await sleep(120);
		}
		window.scrollTo(0, maxY);
		await sleep(200);
	});
}

test("lesson search result cards render pereplet covers after scroll", async ({
	page,
}) => {
	await page.setViewportSize({ width: 390, height: 844 });
	await page.goto("/lessons?q=the");
	await page.waitForLoadState("networkidle");

	const pending = page.locator(
		'[data-lesson-cover][data-lesson-cover-mode="background"]',
	);
	const pendingCount = await pending.count();
	test.skip(
		pendingCount < 2,
		"need at least two pereplet-backed result cards in test data",
	);

	await scrollThroughResults(page);
	await page.evaluate(() => window.scrollTo(0, 0));
	await page.waitForTimeout(200);

	await expect
		.poll(
			async () =>
				page.evaluate(() => {
					const cards = [
						...document.querySelectorAll(
							".lessons-list--compact .lessons-card__inner",
						),
					];
					return cards.every((card) => {
						if (card.querySelector(".lessons-card__cover-bg--uploaded")) {
							return true;
						}
						return Boolean(
							card.querySelector(".lessons-card__cover-bg svg"),
						);
					});
				}),
			{ timeout: 15_000 },
		)
		.toBe(true);

	const svgCount = await page.locator(
		".lessons-list--compact .lessons-card__cover-bg svg",
	).count();
	expect(svgCount).toBeGreaterThanOrEqual(2);
	expect(svgCount).toBe(pendingCount);

	const iconChecks = await page.evaluate(() =>
		[...document.querySelectorAll(".lessons-card__open-icon__btn")].map((btn) => {
			const r = btn.getBoundingClientRect();
			const s = getComputedStyle(btn);
			return {
				w: r.width,
				h: r.height,
				bg: s.backgroundColor,
				visible: r.width >= 34 && r.height >= 34 && s.visibility !== "hidden",
			};
		}),
	);
	expect(iconChecks.length).toBeGreaterThanOrEqual(2);
	for (const check of iconChecks) {
		expect(check.visible).toBe(true);
	}
});