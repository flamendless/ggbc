(function () {
  "use strict";

  document.addEventListener("DOMContentLoaded", function () {
  var page = document.getElementById("calendar-page");
  if (!page) {
    return;
  }
  if (typeof lucide !== "undefined") {
    lucide.createIcons();
  }

  var agenda = document.querySelector(".calendar-agenda");
  var grid = document.querySelector(".calendar__grid");
  if (!agenda || !grid) {
    return;
  }

  grid.querySelectorAll(".calendar__day").forEach(function (link) {
    link.addEventListener("click", function () {
      grid.querySelectorAll(".calendar__day--selected").forEach(function (el) {
        el.classList.remove("calendar__day--selected");
        el.removeAttribute("aria-current");
      });
      link.classList.add("calendar__day--selected");
      link.setAttribute("aria-current", "date");
    });
  });
  });
})();