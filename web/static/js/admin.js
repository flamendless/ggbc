(function () {
  "use strict";

  function showToast(message, type) {
    var container = document.getElementById("toast-container");
    if (!container || !message) return;

    type = type || "error";
    var toast = document.createElement("div");
    toast.className = "toast toast--" + type;
    toast.setAttribute("role", "alert");

    var text = document.createElement("span");
    text.className = "toast__message";
    text.textContent = message;

    var close = document.createElement("button");
    close.type = "button";
    close.className = "toast__close";
    close.setAttribute("aria-label", "Dismiss");
    close.textContent = "\u00d7";

    toast.appendChild(text);
    toast.appendChild(close);
    container.appendChild(toast);

    function dismiss() {
      toast.classList.add("toast--leaving");
      window.setTimeout(function () {
        toast.remove();
      }, 200);
    }

    close.addEventListener("click", dismiss);
    window.setTimeout(dismiss, 6000);

    window.requestAnimationFrame(function () {
      toast.classList.add("toast--visible");
    });
  }

  window.showToast = showToast;

  function initToasts() {
    document.querySelectorAll("[data-toast]").forEach(function (el) {
      showToast(el.getAttribute("data-toast"), el.getAttribute("data-toast-type") || "error");
      el.remove();
    });
  }

  function initSidebar() {
    var sidebar = document.getElementById("admin-sidebar");
    var overlay = document.getElementById("admin-overlay");
    var menuBtn = document.getElementById("admin-menu-btn");
    if (!sidebar || !overlay || !menuBtn) return;

    function open() {
      sidebar.classList.add("is-open");
      overlay.classList.add("is-visible");
      menuBtn.setAttribute("aria-expanded", "true");
    }

    function close() {
      sidebar.classList.remove("is-open");
      overlay.classList.remove("is-visible");
      menuBtn.setAttribute("aria-expanded", "false");
    }

    menuBtn.addEventListener("click", function () {
      if (sidebar.classList.contains("is-open")) {
        close();
      } else {
        open();
      }
    });

    overlay.addEventListener("click", close);

    sidebar.querySelectorAll("a").forEach(function (link) {
      link.addEventListener("click", function () {
        if (window.innerWidth < 768) close();
      });
    });
  }

  function initProfileImageUpload() {
    var form = document.getElementById("admin-settings-form");
    var input = document.getElementById("pastor_photo");
    var upload = document.querySelector(".photo-upload");
    var preview = document.getElementById("pastor_photo_preview");
    if (!form || !input || !upload || !preview) return;

    var maxBytes = parseInt(input.getAttribute("data-max-bytes") || "5242880", 10);
    var allowedTypes = ["image/jpeg", "image/png"];
    var allowedExt = /\.(jpe?g|png)$/i;
    var blobURL = null;

    function revokeBlobURL() {
      if (blobURL) {
        URL.revokeObjectURL(blobURL);
        blobURL = null;
      }
    }

    function setHasImage(hasImage) {
      upload.classList.toggle("photo-upload--has-image", hasImage);
    }

    function validateFile(file) {
      if (!file) return null;
      if (!allowedTypes.includes(file.type) && !allowedExt.test(file.name)) {
        return "Profile photo must be a PNG or JPEG image.";
      }
      if (file.size > maxBytes) {
        return "Profile photo must be 5 MB or smaller.";
      }
      return null;
    }

    preview.addEventListener("error", function () {
      if (preview.getAttribute("src") && preview.src.indexOf("blob:") !== 0) {
        preview.removeAttribute("src");
        setHasImage(false);
      }
    });

    input.addEventListener("change", function () {
      var file = input.files && input.files[0];
      if (!file) return;

      var err = validateFile(file);
      if (err) {
        showToast(err, "error");
        input.value = "";
        return;
      }

      revokeBlobURL();
      blobURL = URL.createObjectURL(file);
      preview.src = blobURL;
      setHasImage(true);
    });

    form.addEventListener("submit", function (e) {
      var file = input.files && input.files[0];
      if (!file) return;
      var err = validateFile(file);
      if (err) {
        e.preventDefault();
        showToast(err, "error");
      }
    });
  }

  function initSettingsTabs() {
    var root = document.querySelector("[data-admin-tabs]");
    if (!root) return;
    var tabs = root.querySelectorAll("[data-tab-target]");
    var panels = document.querySelectorAll("[data-tab-panel]");
    tabs.forEach(function (tab) {
      tab.addEventListener("click", function () {
        var target = tab.getAttribute("data-tab-target");
        tabs.forEach(function (t) {
          t.classList.toggle("is-active", t === tab);
        });
        panels.forEach(function (panel) {
          var match = panel.getAttribute("data-tab-panel") === target;
          panel.hidden = !match;
          panel.classList.toggle("is-active", match);
        });
      });
    });
  }

  function initAdminLoginPasswordToggle() {
    var toggle = document.getElementById("admin-password-toggle");
    var input = document.getElementById("password");
    if (!toggle || !input) return;
    toggle.addEventListener("click", function () {
      var show = input.type === "password";
      input.type = show ? "text" : "password";
      toggle.textContent = show ? "Hide" : "Show";
      toggle.setAttribute("aria-label", show ? "Hide password" : "Show password");
    });
  }

  document.addEventListener("DOMContentLoaded", function () {
    initToasts();
    initSidebar();
    initProfileImageUpload();
    initSettingsTabs();
    initAdminLoginPasswordToggle();
    if (typeof lucide !== "undefined") {
      lucide.createIcons();
    }
  });
})();
