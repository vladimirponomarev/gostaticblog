// gostaticblog default theme: shows the current year in the footer and adds a
// "back to top" button that appears after scrolling.
(function () {
  "use strict";

  var year = document.getElementById("year");
  if (year) {
    year.textContent = String(new Date().getFullYear());
  }

  var button = document.getElementById("to-top");
  if (!button) {
    return;
  }

  function toggle() {
    button.classList.toggle("is-visible", window.scrollY > 480);
  }

  window.addEventListener("scroll", toggle, { passive: true });
  toggle();

  button.addEventListener("click", function () {
    window.scrollTo({ top: 0, behavior: "smooth" });
  });
})();
