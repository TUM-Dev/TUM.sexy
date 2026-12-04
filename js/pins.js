// Pinned links, kept in localStorage as [{n: description, l: subdomain}].
// The Pinned card shows copies of the server-rendered rows, so a pin looks exactly like the link it came from.
(function () {
    const list = document.getElementById("pins");
    if (!list) return;
    const card = document.getElementById("pinned");
    const hint = document.getElementById("pin-hint");
    const count = document.getElementById("pin-count");
    const toast = document.getElementById("toast");
    const KEY = "pins";
    const source = new Map([...document.querySelectorAll(".row")].map(r => [r.dataset.sub, r]));

    function load() {
        try { return JSON.parse(localStorage.getItem(KEY)) || []; } catch (e) { return []; }
    }
    let pins = load();
    const isPinned = sub => pins.some(p => p.l === sub);

    function render() {
        // Pins of routes that no longer exist stay stored but are not shown.
        const shown = pins.filter(p => source.has(p.l));
        list.replaceChildren(...shown.map(function (p) {
            const row = source.get(p.l).cloneNode(true);
            row.classList.add("is-pin");
            row.hidden = false;
            return row;
        }));
        card.hidden = shown.length === 0;
        hint.hidden = shown.length > 0;
        count.textContent = shown.length;
        document.querySelectorAll(".row").forEach(function (row) {
            const pinned = isPinned(row.dataset.sub);
            const button = row.querySelector(".pin-btn");
            button.setAttribute("aria-pressed", pinned);
            button.setAttribute("aria-label", t(pinned ? "unpin" : "pin", { sub: row.dataset.sub }));
        });
    }

    function save(next) {
        pins = next;
        localStorage.setItem(KEY, JSON.stringify(pins));
        render();
    }

    let toastTimer;
    function notify(text, undo) {
        document.getElementById("toast-text").textContent = text;
        document.getElementById("toast-undo").onclick = function () { save(undo); toast.hidden = true; };
        toast.hidden = false;
        clearTimeout(toastTimer);
        toastTimer = setTimeout(() => toast.hidden = true, 5000);
    }

    document.addEventListener("click", function (e) {
        const button = e.target.closest(".pin-btn");
        if (!button) return;
        const row = button.closest(".row");
        const sub = row.dataset.sub;
        const before = pins;
        if (isPinned(sub)) {
            save(pins.filter(p => p.l !== sub));
            notify(t("unpinned", { sub }), before);
        } else {
            save(pins.concat({ n: row.dataset.name, l: sub }));
            notify(t("pinned", { sub }), before);
        }
    });
    window.addEventListener("storage", function (e) { if (e.key === KEY) { pins = load(); render(); } });
    render();
})();
