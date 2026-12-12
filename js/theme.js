// Theme toggle: cycles dark → light → auto (follow the system) → cats, and remembers the choice.
// The inline script in the page head sets data-mode (and data-theme for dark and light) before first paint.
(function () {
    const root = document.documentElement;
    const button = document.getElementById("theme-toggle");
    if (!button) return;
    const modes = ["dark", "light", "auto", "cats"];
    const labels = {
        dark: "Theme: dark. Switch to light",
        light: "Theme: light. Switch to auto",
        auto: "Theme: auto, follows your system. Switch to cats",
        cats: "Theme: cats. Switch to dark",
    };
    let catRequest = 0;

    // A random cat GIF from TheCatAPI behind the page. The CSS puts the content on a panel so it stays readable.
    function showCat() {
        const request = ++catRequest;
        fetch("https://api.thecatapi.com/v1/images/search?mime_types=gif&limit=1")
            .then(r => r.json())
            .then(function ([found]) {
                const url = found && new URL(found.url);
                if (request !== catRequest || !url || url.protocol !== "https:") return;
                document.body.style.backgroundImage = "url(" + JSON.stringify(url.href) + ")";
            })
            .catch(function () {});
    }
    function hideCat() {
        catRequest++;
        document.body.style.backgroundImage = "";
    }

    function apply(mode) {
        root.dataset.mode = mode;
        if (mode === "dark" || mode === "light") root.dataset.theme = mode;
        else delete root.dataset.theme;
        button.setAttribute("aria-label", labels[mode]);
        button.title = labels[mode];
        if (mode === "cats") showCat();
        else hideCat();
    }

    button.addEventListener("click", function () {
        const next = modes[(modes.indexOf(root.dataset.mode) + 1) % modes.length];
        try {
            if (next === "auto") localStorage.removeItem("theme");
            else localStorage.setItem("theme", next);
        } catch (e) {}
        apply(next);
    });
    apply(modes.includes(root.dataset.mode) ? root.dataset.mode : "auto");
})();
