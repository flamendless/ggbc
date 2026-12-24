(function () {
  function bindPasswordToggle() {
    var btn = document.getElementById("anon-password-toggle");
    var input = document.getElementById("password");
    if (!btn || !input) return;
    btn.addEventListener("click", function () {
      var show = input.type === "password";
      input.type = show ? "text" : "password";
      btn.textContent = show ? "Hide" : "Show";
    });
  }

  function bindOccasionOther() {
    var sel = document.getElementById("occasion");
    var wrap = document.getElementById("occasion-other-wrap");
    var other = document.getElementById("occasion_other");
    if (!sel || !wrap || !other) return;
    function sync() {
      var isOther = sel.value === "OTHER";
      wrap.hidden = !isOther;
      other.required = isOther;
    }
    sel.addEventListener("change", sync);
    sync();
  }

  function bindDropzone() {
    var zone = document.getElementById("anon-dropzone");
    var input = document.getElementById("file");
    var preview = document.getElementById("anon-file-preview");
    if (!zone || !input) return;

    function showFile(file) {
      if (!preview || !file) return;
      preview.textContent = file.name + " (" + Math.max(1, Math.round(file.size / 1024)) + " KB)";
      preview.classList.add("is-visible");
    }

    zone.addEventListener("click", function () {
      input.click();
    });
    zone.addEventListener("dragover", function (e) {
      e.preventDefault();
      zone.classList.add("is-dragover");
    });
    zone.addEventListener("dragleave", function () {
      zone.classList.remove("is-dragover");
    });
    zone.addEventListener("drop", function (e) {
      e.preventDefault();
      zone.classList.remove("is-dragover");
      if (e.dataTransfer.files && e.dataTransfer.files[0]) {
        input.files = e.dataTransfer.files;
        showFile(e.dataTransfer.files[0]);
      }
    });
    input.addEventListener("change", function () {
      if (input.files && input.files[0]) showFile(input.files[0]);
    });
  }

  document.addEventListener("DOMContentLoaded", function () {
    bindPasswordToggle();
    bindOccasionOther();
    bindDropzone();
  });
})();