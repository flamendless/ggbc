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

export function coverOptionsForLesson(lessonId) {
	const seed = hash32("ggbc-lesson|" + lessonId);
	const styleEntry = ALLOWED_STYLES[seed % ALLOWED_STYLES.length];
	const variantCount = Math.max(1, styleEntry.variants?.length ?? 1);
	const variant = Math.floor(seed / ALLOWED_STYLES.length) % variantCount;
	const safeId = "lc-" + String(lessonId).replace(/[^a-zA-Z0-9_-]/g, "_");
	return { style: styleEntry.id, variant, id: safeId };
}

function coverPayload(el) {
	const mode = el.dataset.lessonCoverMode || "inline";
	const lessonId = el.dataset.lessonId || el.dataset.coverTitle || "lesson";
	if (mode === "background") {
		// Pattern only — avoid large pereplet title/type behind card copy.
		return { title: "\u00a0", author: "\u00a0", lessonId };
	}
	const title = (el.dataset.coverTitle || "").trim() || "Sermon notes";
	const author = (el.dataset.coverAuthor || "GGBC").trim() || "GGBC";
	return { title, author, lessonId };
}

async function loadCoverFonts(fonts) {
	if (!fonts?.length) return;
	await Promise.all(fonts.map((f) => document.fonts.load(f)));
}

/**
 * @param {HTMLElement} el mount node (inline SVG or background layer)
 */
export async function mountLessonCover(el) {
	if (el.dataset.coverMounted === "1") return;
	const mode = el.dataset.lessonCoverMode || "inline";
	const { title, author, lessonId } = coverPayload(el);

	try {
		const opts = coverOptionsForLesson(lessonId);
		const cover = drawCover({ title, author }, opts);
		await loadCoverFonts(cover.fonts);
		el.innerHTML = cover.svg;
		const svg = el.querySelector("svg");
		if (svg && mode === "background") {
			svg.setAttribute("preserveAspectRatio", "xMidYMid slice");
			svg.removeAttribute("width");
			svg.removeAttribute("height");
			svg.querySelectorAll("text").forEach((node) => node.remove());
		}
		el.hidden = false;
		el.dataset.coverMounted = "1";

		if (mode === "background") {
			const card = el.closest(".lessons-card__inner");
			card?.classList.add("is-cover-generated");
			const scrim = card?.querySelector(".lessons-card__cover-scrim");
			if (scrim) scrim.hidden = false;
			return;
		}

		const root = el.closest(".lesson-detail__cover");
		const fallback = root?.querySelector("[data-lesson-cover-fallback]");
		if (fallback) fallback.hidden = true;
		root?.classList.add("is-generated");
	} catch (err) {
		console.warn("lesson cover generation failed", err);
		if (mode === "inline") {
			const fallback = el
				.closest(".lesson-detail__cover")
				?.querySelector("[data-lesson-cover-fallback]");
			if (fallback) fallback.hidden = false;
		}
	}
}

export function initInlineLessonCovers() {
	document
		.querySelectorAll('[data-lesson-cover][data-lesson-cover-mode="inline"]')
		.forEach((el) => {
			void mountLessonCover(el);
		});
}

const LAZY_CARD_ROOT_MARGIN_PX = 200;

function cardNearViewport(card) {
	const rect = card.getBoundingClientRect();
	const top = -LAZY_CARD_ROOT_MARGIN_PX;
	const bottom = window.innerHeight + LAZY_CARD_ROOT_MARGIN_PX;
	return rect.bottom >= top && rect.top <= bottom;
}

function scanPendingCardCovers() {
	document
		.querySelectorAll(
			'[data-lesson-cover][data-lesson-cover-mode="background"]:not([data-cover-mounted="1"])',
		)
		.forEach((cover) => {
			const card = cover.closest(".lessons-card__inner");
			if (card && cardNearViewport(card)) void mountLessonCover(cover);
		});
}

export function initLazyCardCovers() {
	const nodes = document.querySelectorAll(
		'[data-lesson-cover][data-lesson-cover-mode="background"]',
	);
	if (!nodes.length) return;

	if (!("IntersectionObserver" in window)) {
		nodes.forEach((el) => void mountLessonCover(el));
		return;
	}

	scanPendingCardCovers();

	let scrollQueued = false;
	const onScroll = () => {
		if (scrollQueued) return;
		scrollQueued = true;
		requestAnimationFrame(() => {
			scrollQueued = false;
			scanPendingCardCovers();
		});
	};
	window.addEventListener("scroll", onScroll, { passive: true });

	const margin = `${LAZY_CARD_ROOT_MARGIN_PX}px 0px ${LAZY_CARD_ROOT_MARGIN_PX}px 0px`;
	const io = new IntersectionObserver(
		(entries) => {
			entries.forEach((entry) => {
				if (!entry.isIntersecting) return;
				const cover = entry.target.querySelector(
					'[data-lesson-cover][data-lesson-cover-mode="background"]',
				);
				if (!cover || cover.dataset.coverMounted === "1") {
					io.unobserve(entry.target);
					return;
				}
				void mountLessonCover(cover);
			});
		},
		{ rootMargin: margin, threshold: 0 },
	);

	nodes.forEach((el) => {
		const card = el.closest(".lessons-card__inner");
		if (card) io.observe(card);
		else void mountLessonCover(el);
	});
}