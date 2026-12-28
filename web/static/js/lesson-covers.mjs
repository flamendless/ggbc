import {
	initInlineLessonCovers,
	initLazyCardCovers,
} from "/static/js/lesson-cover-core.mjs";

function init() {
	initInlineLessonCovers();
	initLazyCardCovers();
}

if (document.readyState === "loading") {
	document.addEventListener("DOMContentLoaded", init);
} else {
	init();
}