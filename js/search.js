// Filters the link list as you type. Enter opens the first match, "/" focuses the box, Escape clears it.
(function () {
    const box = document.getElementById("searchbox");
    if (!box) return;
    const norm = s => s.normalize("NFKD").replace(/[̀-ͯ]/g, "").toLowerCase();
    const status = document.getElementById("search-status");
    const noResults = document.getElementById("no-results");
    const others = document.getElementById("othersSection");
    const groups = [...document.querySelectorAll(".group:not(.pinned-card)")];
    // The section index shows how many links of each section match.
    const index = [...document.querySelectorAll(".jump-link")].map(a => ({ a, count: a.querySelector(".jump-count"), target: document.querySelector(a.hash) }))
        .filter(e => e.count && e.target);
    index.forEach(e => { e.total = e.count.textContent; });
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
            count.textContent = searching ? t("countOf", { n: visible, total: count.dataset.total }) : count.dataset.total;
        });
        index.forEach(function (e) {
            const n = searching ? e.target.querySelectorAll(".row:not([hidden]), .tool-item:not([hidden])").length : e.total;
            e.count.textContent = n;
            e.a.classList.toggle("is-empty", searching && n === 0);
        });
        const semesters = document.getElementById("semesters");
        if (semesters) semesters.hidden = searching && !semesters.querySelector(".row:not([hidden])");
        if (others) others.open = searching;
        noResults.hidden = !searching || hits + toolHits > 0;
        document.getElementById("no-results-query").textContent = box.value.trim();
        document.querySelectorAll(".is-target").forEach(el => el.classList.remove("is-target"));
        const target = searching && firstMatch();
        if (target) target.classList.add("is-target");
        const touch = matchMedia("(hover: none)").matches ? "Touch" : "";
        const shown = hits + toolHits;
        status.textContent = !searching || shown === 0 ? "" : shown === 1 ? t("matchOne" + touch, {}) : t("matchMany" + touch, { n: shown });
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
        if (toolsCount) toolsCount.textContent = terms.length ? t("countOf", { n: n, total: tools.length }) : tools.length;
        if (toolsCard) toolsCard.hidden = terms.length > 0 && n === 0;
        return n;
    }

    // Highlight the jump bar link of the section under the bar.
    const jumpLinks = [...document.querySelectorAll(".jump-link")];
    const targets = jumpLinks.map(a => document.querySelector(a.hash));
    function markCurrent() {
        let current = -1;
        const line = innerHeight * 0.35;
        targets.forEach(function (el, i) { if (el && el.offsetParent !== null && el.getBoundingClientRect().top <= line) current = i; });
        if (current < 0) current = 0; // The first section is current until another one scrolls in.
        jumpLinks.forEach((a, i) => a.classList.toggle("is-current", i === current));
    }
    addEventListener("scroll", markCurrent, { passive: true });

    // Following a link to the collapsed Others section opens it.
    function openTarget() { if (location.hash === "#othersSection" && others) others.open = true; }
    addEventListener("hashchange", openTarget);
    document.querySelectorAll('a[href="#othersSection"]').forEach(a => a.addEventListener("click", () => { if (others) others.open = true; }));
    openTarget();
    markCurrent();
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
