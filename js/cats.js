// Cats mode: a random cat GIF from TheCatAPI as the page background.
fetch("https://api.thecatapi.com/v1/images/search?mime_types=gif&limit=1")
    .then(r => r.json())
    .then(function ([cat]) {
        const url = cat && new URL(cat.url);
        if (!url || url.protocol !== "https:") return;
        document.body.style.backgroundImage = "url(" + JSON.stringify(url.href) + ")";
        document.body.classList.add("cats");
    })
    .catch(function () {});
