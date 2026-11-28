(() => {
  const root = document.documentElement;
  const system = matchMedia("(prefers-color-scheme: dark)");
  function apply() {
    let selected;
    try {
      selected = localStorage.getItem("shadcn-mygo-theme");
    } catch {
      // Storage can be unavailable in embedded pages.
    }
    root.dataset.mygoTheme = selected || (system.matches ? "dark" : "light");
  }
  system.addEventListener("change", apply);
  window.addEventListener("storage", apply);
  apply();
})();
