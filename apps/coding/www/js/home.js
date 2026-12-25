import { lang, applyStrings } from "./i18n.js";
applyStrings();
for (const id of ["go-python", "go-blocks"]) {
  const a = document.getElementById(id);
  a.href = `${a.getAttribute("href")}?lang=${lang}`;
}
