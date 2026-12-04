// t("pinned", {sub: "ds"}) returns the page language's message, from the JSON the server renders into #i18n.
window.t = (function () {
    let messages = {};
    try { messages = JSON.parse(document.getElementById("i18n").textContent); } catch (e) {}
    return function (key, values) {
        return (messages[key] || key).replace(/\{(\w+)\}/g, (_, name) => values[name]);
    };
})();
