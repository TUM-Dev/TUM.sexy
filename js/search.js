// Filters the link list as you type. Enter opens the first match, "/" focuses the box, Escape clears it.
(function () {
    const box = document.getElementById("searchbox");
    if (!box) return;
    const norm = s => s.normalize("NFKD").replace(/[̀-ͯ]/g, "").toLowerCase();
    const status = document.getElementById("search-status");
    const noResults = document.getElementById("no-results");
    const others = document.getElementById("othersSection");
    const groups = [...document.querySelectorAll(".group:not(.pinned-card)")];
    groups.forEach(g => { const c = g.querySelector(".count"); c.dataset.total = c.textContent; });
    const rows = [...document.querySelectorAll(".row:not(.is-pin)")].map(function (row) {
        const slug = row.querySelector(".slug");
        const desc = row.querySelector(".desc");
        return { row, slug, desc, sub: row.dataset.sub, name: desc.textContent,
                 text: norm(row.dataset.sub + " " + desc.textContent) };
    });

    // Wraps the first occurrence of each term in <mark>; offsets survive NFKD because we strip only combining marks.
    function highlight(el, text, terms) {
        const n = norm(text);
        const ranges = [];
        terms.forEach(function (t) { const i = n.indexOf(t); if (i >= 0) ranges.push([i, i + t.length]); });
        ranges.sort((a, b) => a[0] - b[0]);
        const parts = [];
        let at = 0;
        ranges.forEach(function ([s, e]) {
            if (s < at || n.length !== text.length) return;
            parts.push(document.createTextNode(text.slice(at, s)));
            const m = document.createElement("mark");
            m.textContent = text.slice(s, e);
            parts.push(m);
            at = e;
        });
        parts.push(document.createTextNode(text.slice(at)));
        return parts;
    }

    function render(entry, terms) {
        const tld = entry.slug.querySelector(".tld");
        entry.slug.replaceChildren(...highlight(entry.slug, entry.sub, terms), tld);
        entry.desc.replaceChildren(...highlight(entry.desc, entry.name, terms));
    }

    function filter() {
        const q = norm(box.value.trim());
        const terms = q.split(/\s+/).filter(Boolean);
        const searching = terms.length > 0;
        document.body.classList.toggle("searching", searching);
        let hits = 0;
        const toolHits = filterTools(terms);
        rows.forEach(function (e) {
            const match = terms.every(t => e.text.includes(t));
            e.row.hidden = !match;
            if (match) hits++;
            render(e, terms);
        });
        groups.forEach(function (g) {
            const visible = g.querySelectorAll(".row:not([hidden])").length;
            g.hidden = searching && visible === 0;
            const count = g.querySelector(".count");
            count.textContent = searching ? visible + " of " + count.dataset.total : count.dataset.total;
        });
        const semesters = document.getElementById("semesters");
        if (semesters) semesters.hidden = searching && !semesters.querySelector(".row:not([hidden])");
        if (others) others.open = searching;
        noResults.hidden = !searching || hits + toolHits > 0;
        document.getElementById("no-results-query").textContent = box.value.trim();
        document.querySelectorAll(".is-target").forEach(el => el.classList.remove("is-target"));
        const target = searching && firstMatch();
        if (target) target.classList.add("is-target");
        const shown = hits + toolHits;
        const enter = matchMedia("(hover: none)").matches ? "" : shown === 1 ? " Press Enter to open it." : " Press Enter to open the first one.";
        status.textContent = !searching || shown === 0 ? "" : (shown === 1 ? "1 result." : shown + " results.") + enter;
        clear.hidden = box.value === "";
    }

    // Exact short names win, so "ds" + Enter goes to ds.tum.sexy even if another row matches first.
    function firstMatch() {
        const q = norm(box.value.trim());
        if (!q) return null;
        const exact = rows.find(e => e.sub === q);
        if (exact) return exact.row;
        const row = rows.map(e => e.row).find(r => !r.hidden && r.offsetParent !== null);
        if (row) return row;
        const tool = tools.find(e => !e.li.hidden); // No link matches, but a student project does.
        return tool ? tool.li : null;
    }

    box.addEventListener("input", filter);
    const clear = document.getElementById("search-clear");
    clear.addEventListener("click", function () { box.value = ""; filter(); box.focus(); });

    // Student projects are searched by name, description and address.
    const toolsCard = document.getElementById("tools");
    const toolsCount = document.getElementById("tools-count");
    const tools = [...document.querySelectorAll(".tool-item")].map(li => ({ li, text: norm(li.textContent) }));
    function filterTools(terms) {
        let n = 0;
        tools.forEach(function (e) { const match = terms.every(t => e.text.includes(t)); e.li.hidden = !match; if (match) n++; });
        if (toolsCount) toolsCount.textContent = terms.length ? n + " of " + tools.length : tools.length;
        if (toolsCard) toolsCard.hidden = terms.length > 0 && n === 0;
        return n;
    }

    // Following a link to the collapsed Others section opens it.
    function openTarget() { if (location.hash === "#othersSection" && others) others.open = true; }
    addEventListener("hashchange", openTarget);
    document.querySelectorAll('a[href="#othersSection"]').forEach(a => a.addEventListener("click", () => { if (others) others.open = true; }));
    openTarget();
    box.addEventListener("keydown", function (e) {
        if (e.key === "Enter") {
            const row = firstMatch();
            if (row) location.href = row.querySelector("a").href;
        } else if (e.key === "Escape") {
            box.value = "";
            filter();
        }
    });
    document.addEventListener("keydown", function (e) {
        if (e.key === "/" && document.activeElement !== box && !/input|textarea/i.test(document.activeElement.tagName)) {
            e.preventDefault();
            box.focus();
            box.scrollIntoView({ block: "center" });
        }
    });
    if (box.value) filter();
})();
