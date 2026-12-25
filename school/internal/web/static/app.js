// Small helpers. Every page works without this file.
"use strict";
document.addEventListener("submit", (e) => {
  const f = e.target.closest("form.confirm");
  if (f && !window.confirm(f.dataset.confirm || "")) e.preventDefault();
});
document.addEventListener("click", (e) => {
  if (e.target.closest("[data-print]")) window.print();
});
document.addEventListener("focusin", (e) => {
  if (e.target.matches("input.copy")) e.target.select();
});
