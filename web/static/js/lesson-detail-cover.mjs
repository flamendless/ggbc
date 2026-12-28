import { drawCover, STYLES } from "/static/vendor/knigopis-pereplet/0.2.1/dist/index.js";

/** Styles that may include figurative, religious, or building-heavy artwork. */
const EXCLUDED_STYLE_IDS = new Set([
	"manuscript",
	"east",
	"antique",
	"arch",
	"ornament",
	"girih",
	"avant",
	"space",
]);

const ALLOWED_STYLES = STYLES.filter((s) => !EXCLUDED_STYLE_IDS.has(s.id));

function hash32(str) {
	let h = 2166136261;
	for (let i = 0; i < str.length; i++) {
		h ^= str.charCodeAt(i);
		h = Math.imul(h, 16777619);
	}
	return h >>> 0;
}

function coverOptionsForLesson(lessonId) {
	const seed = hash32("ggbc-lesson|" + lessonId);
	const styleEntry = ALLOWED_STYLES[seed % ALLOWED_STYLES.length];
	const variantCount = Math.max(1, styleEntry.variants?.length ?? 1);
	const variant = Math.floor(seed / ALLOWED_STYLES.length) % variantCount;
	const safeId = "lc-" + String(lessonId).replace(/[^a-zA-Z0-9_-]/g, "_");
	return { style: styleEntry.id, variant, id: safeId };
}

async function renderCover(el) {
	const title = (el.dataset.coverTitle || "").trim() || "Sermon notes";
	const author = (el.dataset.coverAuthor || "GGBC").trim() || "GGBC";
	const lessonId = el.dataset.lessonId || title;
	const root = el.closest(".lesson-detail__cover");
	const fallback = root?.querySelector("[data-lesson-cover-fallback]");

	try {
		const opts = coverOptionsForLesson(lessonId);
		const cover = drawCover({ title, author }, opts);
		if (cover.fonts?.length) {
			await Promise.all(cover.fonts.map((f) => document.fonts.load(f)));
		}
		el.innerHTML = cover.svg;
		el.hidden = false;
		if (fallback) fallback.hidden = true;
		root?.classList.add("is-generated");
	} catch (err) {
		console.warn("lesson cover generation failed", err);
		if (fallback) fallback.hidden = false;
	}
}

function initLessonDetailCovers() {
	document.querySelectorAll("[data-lesson-cover]").forEach((el) => {
		void renderCover(el);
	});
}

if (document.readyState === "loading") {
	document.addEventListener("DOMContentLoaded", initLessonDetailCovers);
} else {
	initLessonDetailCovers();
}