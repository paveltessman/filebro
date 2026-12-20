(() => {
  const key = "filebro-theme";
  const stylesheet = document.getElementById("dark-theme");
  let theme = "system";

  function apply(value) {
    theme = ["light", "dark"].includes(value) ? value : "system";
    const media = { system: "(prefers-color-scheme: dark)", light: "not all", dark: "all" };
    stylesheet.media = media[theme];
  }

  try {
    apply(localStorage.getItem(key));
  } catch {
    // The stylesheet already follows the system when storage is disabled.
  }

  document.addEventListener("DOMContentLoaded", () => {
    const choice = document.getElementById("theme-choice");
    choice.value = theme;
    choice.addEventListener("change", () => {
      apply(choice.value);
      try {
        localStorage.setItem(key, theme);
      } catch {
        // The selection still applies to this page.
      }
    });
    window.addEventListener("storage", event => {
      if (event.key === key || event.key === null) {
        apply(event.newValue);
        choice.value = theme;
      }
    });
  });
})();
