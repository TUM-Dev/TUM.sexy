// /cats and ?cats=1 open the page in the cats theme without saving it. It runs before theme.js, which shows the cat.
document.documentElement.dataset.mode = "cats";
delete document.documentElement.dataset.theme;
