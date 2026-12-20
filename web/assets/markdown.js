const width = document.querySelector("#markdown-width");
const article = document.querySelector("#markdown-document");

function applyWidth() {
  article.style.maxWidth = width.value;
}

width.addEventListener("change", applyWidth);
applyWidth();
