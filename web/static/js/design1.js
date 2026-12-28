(function () {
  "use strict";

  document.addEventListener("DOMContentLoaded", function () {
    initStoryRail();
    initSnapStrips();
    initLibrarySearchShortcut();
    initCalendarDesign1();
    initCopyLessonLink();
    initLessonDetailHeroLayout();
  });

  function initStoryRail() {
    var links = document.querySelectorAll("[data-story-link]");
    if (!links.length || !("IntersectionObserver" in window)) return;

    var sections = [];
    links.forEach(function (link) {
      var id = link.getAttribute("href");
      if (!id || id.charAt(0) !== "#") return;
      var el = document.querySelector(id);
      if (el) sections.push({ link: link, el: el });
    });

    var observer = new IntersectionObserver(
      function (entries) {
        entries.forEach(function (entry) {
          if (entry.isIntersecting) {
            sections.forEach(function (s) {
              s.link.classList.toggle("is-active", s.el === entry.target);
            });
          }
        });
      },
      { rootMargin: "-40% 0px -45% 0px", threshold: 0 }
    );

    sections.forEach(function (s) {
      observer.observe(s.el);
    });
  }

  function initSnapStrips() {
    document.querySelectorAll("[data-snap-strip]").forEach(function (strip) {
      if (window.matchMedia("(prefers-reduced-motion: reduce)").matches) return;
    });
  }

  function initLibrarySearchShortcut() {
    var input = document.querySelector("[data-library-search]");
    if (!input) return;
    document.addEventListener("keydown", function (e) {
      if (e.key !== "/" || e.metaKey || e.ctrlKey || e.altKey) return;
      var tag = (document.activeElement && document.activeElement.tagName) || "";
      if (tag === "INPUT" || tag === "TEXTAREA" || tag === "SELECT") return;
      e.preventDefault();
      input.focus();
    });
  }

  function initCalendarDesign1() {
    var page = document.getElementById("calendar-page");
    if (!page) return;

    var agendaPanel = page.querySelector('[data-calendar-panel="agenda"]');
    var monthPanel = page.querySelector('[data-calendar-panel="month"]');
    var toggles = page.querySelectorAll("[data-calendar-view]");

    toggles.forEach(function (btn) {
      btn.addEventListener("click", function () {
        var view = btn.getAttribute("data-calendar-view");
        toggles.forEach(function (b) {
          var active = b === btn;
          b.classList.toggle("is-active", active);
          b.setAttribute("aria-selected", active ? "true" : "false");
        });
        if (agendaPanel) agendaPanel.hidden = view !== "agenda";
        if (monthPanel) monthPanel.hidden = view !== "month";
        if (view === "month" && typeof lucide !== "undefined") {
          lucide.createIcons();
        }
      });
    });

    var chips = page.querySelectorAll("[data-calendar-filters] [data-filter]");
    chips.forEach(function (chip) {
      chip.addEventListener("click", function () {
        chips.forEach(function (c) {
          c.classList.toggle("is-active", c === chip);
        });
        var filter = chip.getAttribute("data-filter");
        page.querySelectorAll(".calendar-agenda-row").forEach(function (row) {
          if (filter === "all") {
            row.classList.remove("is-filtered");
            return;
          }
          var match = row.getAttribute("data-event-filter") === filter;
          row.classList.toggle("is-filtered", !match);
        });
      });
    });
  }

  function initLessonDetailHeroLayout() {
    var hero = document.querySelector(".lesson-detail__hero");
    if (!hero) return;
    var cover = hero.querySelector(".lesson-detail__cover");
    var main = hero.querySelector(".lesson-detail__main");
    if (!cover || !main) return;

    var mq = window.matchMedia("(min-width: 900px)");

    function sync() {
      if (!mq.matches) {
        main.style.height = "";
        return;
      }
      main.style.height = cover.offsetHeight + "px";
    }

    sync();
    mq.addEventListener("change", sync);
    if (typeof ResizeObserver !== "undefined") {
      var ro = new ResizeObserver(sync);
      ro.observe(cover);
    } else {
      window.addEventListener("resize", sync);
    }
  }

  function initCopyLessonLink() {
    document.querySelectorAll("[data-copy-link]").forEach(function (btn) {
      btn.addEventListener("click", function () {
        var path = btn.getAttribute("data-copy-link");
        if (!path) return;
        var url = window.location.origin + path;
        if (navigator.clipboard && navigator.clipboard.writeText) {
          navigator.clipboard.writeText(url).then(function () {
            btn.textContent = "Copied!";
            setTimeout(function () {
              btn.innerHTML = '<i data-lucide="link" aria-hidden="true"></i> Copy link';
              if (typeof lucide !== "undefined") lucide.createIcons();
            }, 2000);
          });
        }
      });
    });
  }
})();