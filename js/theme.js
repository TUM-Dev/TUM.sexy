// Theme toggle: follows the system until the user picks one, then remembers it.
(function () {
    const root = document.documentElement;
    const button = document.getElementById("theme-toggle");
    if (!button) return;
    const isDark = () => root.dataset.theme ? root.dataset.theme === "dark" : matchMedia("(prefers-color-scheme: dark)").matches;
    const label = () => button.setAttribute("aria-label", t(isDark() ? "themeLight" : "themeDark"));
    label();
    button.addEventListener("click", function () {
        root.dataset.theme = isDark() ? "light" : "dark";
        try { localStorage.setItem("theme", root.dataset.theme); } catch (e) {}
        label();
    });
})();
