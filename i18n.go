package main

import (
	"fmt"
	"html/template"
	"net/http"
	"strings"
)

// languages the site is rendered in. The first is the default.
var languages = []string{"en", "de"}

// messages holds every user-facing string by key, then language. Keys starting with "js." go to the
// scripts; the rest are used in templates through t and th. Values may hold fmt verbs, and {placeholders}
// for the scripts.
var messages = map[string]map[string]string{
	"meta.description": {"en": "Helpful links, subdomains, redirects and tools for students of the Technical University Munich (TUM)", "de": "Hilfreiche Links, Subdomains, Weiterleitungen und Tools für Studierende der Technischen Universität München (TUM)"},
	"title.front":      {"en": "Fancy stuff related to TUM", "de": "Nützliches rund um die TUM"},
	"title.eduroam":    {"en": "Configure eduroam Wifi", "de": "eduroam sicher einrichten"},

	"nav.home":   {"en": "tum.sexy home", "de": "tum.sexy Startseite"},
	"nav.site":   {"en": "Site", "de": "Website"},
	"nav.tools":  {"en": "Projects", "de": "Projekte"},
	"nav.github": {"en": "Source code on GitHub", "de": "Quellcode auf GitHub"},
	"nav.theme":  {"en": "Switch between light and dark theme", "de": "Zwischen hellem und dunklem Design wechseln"},
	"nav.add":    {"en": "Add a link", "de": "Link hinzufügen"},
	// The switch names the other language in that language, so it is marked up with lang and hreflang.
	"lang.switch":       {"en": "Deutsch", "de": "English"},
	"lang.switch.label": {"en": "Diese Seite auf Deutsch", "de": "This page in English"},

	"footer.run":    {"en": `Run by students in <a href="https://tum.dev">TUM Dev</a>. Not an official TUM website.`, "de": `Betrieben von Studierenden bei <a href="https://tum.dev">TUM Dev</a>. Keine offizielle Website der TUM.`},
	"footer.nav":    {"en": "Footer", "de": "Fußzeile"},
	"footer.add":    {"en": "Add a link", "de": "Link hinzufügen"},
	"footer.source": {"en": "Source code", "de": "Quellcode"},
	"footer.cats":   {"en": "Gimme' cats!", "de": "Katzen, bitte!"},

	"hero.title":         {"en": "Short links to TUM courses and services", "de": "Kurzlinks zu TUM-Kursen und -Diensten"},
	"hero.example.label": {"en": "Example: %s.tum.sexy opens %s", "de": "Beispiel: %s.tum.sexy öffnet %s"},
	"hero.eyebrow":       {"en": "%d short links, run by students", "de": "%d Kurzlinks, von Studierenden gepflegt"},
	"search.placeholder": {"en": "Search courses and tools", "de": "Kurse und Tools suchen"},
	"search.clear":       {"en": "Clear search", "de": "Suche leeren"},
	"search.label":       {"en": "Search links", "de": "Links durchsuchen"},

	"jump.label":        {"en": "Sections", "de": "Abschnitte"},
	"jump.semesters":    {"en": "Semesters", "de": "Semester"},
	"semesters.label":   {"en": "Courses by semester", "de": "Kurse nach Semester"},
	"section.Special":   {"en": "General", "de": "Allgemein"},
	"section.Electives": {"en": "Electives", "de": "Wahlfächer"},
	"section.Others":    {"en": "Others", "de": "Sonstige"},
	"others.hint":       {"en": "Older courses and rarely used links", "de": "Ältere Kurse und selten genutzte Links"},

	"pinned.title":      {"en": "Pinned", "de": "Angepinnt"},
	"pinned.hint":       {"en": "Saved in this browser", "de": "In diesem Browser gespeichert"},
	"pin.hint.before":   {"en": "Use a link often? Click", "de": "Nutzt du einen Link oft? Klick auf"},
	"pin.hint.after":    {"en": "next to it to pin it to the top.", "de": "daneben, um ihn oben anzupinnen."},
	"pin.label":         {"en": "Pin %s.tum.sexy", "de": "%s.tum.sexy anpinnen"},
	"pin.tooltip":       {"en": "Pin to the top", "de": "Oben anpinnen"},
	"toast.undo":        {"en": "Undo", "de": "Rückgängig"},
	"noresults.before":  {"en": "Nothing matches “", "de": "Keine Treffer für „"},
	"noresults.after":   {"en": "”", "de": "“"},
	"noresults.text":    {"en": `Try the course’s short name or a word from its title. Still missing? <a href="https://github.com/TUM-Dev/TUM.sexy/tree/master/redirect">Add it on GitHub</a>.`, "de": `Versuch es mit dem Kurznamen oder einem Wort aus dem Titel. Fehlt der Link? <a href="https://github.com/TUM-Dev/TUM.sexy/tree/master/redirect">Füg ihn auf GitHub hinzu</a>.`},
	"tools.title":       {"en": "Student projects", "de": "Studentische Projekte"},
	"contribute.title":  {"en": "Missing something?", "de": "Fehlt etwas?"},
	"contribute.text":   {"en": "Every link on this page is one line in <code>redirect/routes.go</code>. Add yours in a pull request.", "de": "Jeder Link auf dieser Seite ist eine Zeile in <code>redirect/routes.go</code>. Füg deinen per Pull Request hinzu."},
	"contribute.button": {"en": "Add a link", "de": "Link hinzufügen"},

	"tool.cal.name":     {"en": "Calendar Proxy", "de": "Kalender-Proxy"},
	"tool.cal.desc":     {"en": "Cleans up the TUMonline iCal feed: “Tutorübung” becomes “TÜ”, and locations work in map apps.", "de": "Räumt den iCal-Export von TUMonline auf: Aus „Tutorübung“ wird „TÜ“, und Orte funktionieren in Karten-Apps."},
	"tool.menu.name":    {"en": "TUM.Menu", "de": "TUM.Menu"},
	"tool.menu.desc":    {"en": "The Mensa menu (Speiseplan), one tap away.", "de": "Der Speiseplan der Mensa, nur einen Tipp entfernt."},
	"tool.rooms.name":   {"en": "MI Raumbelegungen", "de": "MI-Raumbelegungen"},
	"tool.rooms.desc":   {"en": "Room bookings in the MI building.", "de": "Raumbelegungen im MI-Gebäude."},
	"tool.eduroam.name": {"en": "eduroam, done right", "de": "eduroam, aber richtig"},
	"tool.eduroam.desc": {"en": "Set up the campus Wi-Fi without leaking your password.", "de": "Richte das Campus-WLAN ein, ohne dein Passwort preiszugeben."},
	"tool.scraper.name": {"en": "TUM Video Scraper", "de": "TUM Video Scraper"},
	"tool.scraper.desc": {"en": "Download and jump-cut lectures from live.rbg.tum.de and Panopto.", "de": "Lädt Vorlesungen von live.rbg.tum.de und Panopto herunter und schneidet Pausen heraus."},
	"tool.artemis.name": {"en": "artemis-dl", "de": "artemis-dl"},
	"tool.artemis.desc": {"en": "Download your Artemis programming exercises in one go.", "de": "Lädt deine Artemis-Programmieraufgaben in einem Rutsch herunter."},
	"tool.ersti.name":   {"en": "Ersti Tipps", "de": "Ersti-Tipps"},
	"tool.ersti.desc":   {"en": "Tips for your first semester, collected by students.", "de": "Tipps fürs erste Semester, gesammelt von Studierenden."},
	"tool.pret.name":    {"en": "Sexi Pretschi", "de": "Sexi Pretschi"},
	"tool.pret.desc":    {"en": "The tum.sexy mini game. For the break between lectures.", "de": "Das tum.sexy-Minispiel. Für die Pause zwischen zwei Vorlesungen."},

	"edu.title":         {"en": "How to configure your eduroam securely", "de": "So richtest du eduroam sicher ein"},
	"edu.lede":          {"en": "Set up wrongly, eduroam lets third parties read your TUM password in plain text.", "de": "Falsch eingerichtet können Dritte dein TUM-Passwort im Klartext mitlesen."},
	"edu.android.title": {"en": "Android", "de": "Android"},
	"edu.android.text":  {"en": `The built-in setup is secure without extra tools. Follow the <a href="https://doku.lrz.de/pages/viewpage.action?pageId=39093089">LRZ setup instructions</a> step by step.`, "de": `Die eingebaute Einrichtung ist auch ohne Zusatztools sicher. Folge Schritt für Schritt der <a href="https://doku.lrz.de/pages/viewpage.action?pageId=39093089">Anleitung des LRZ</a>.`},
	"edu.app.title":     {"en": "iOS, macOS, Windows and Linux", "de": "iOS, macOS, Windows und Linux"},
	"edu.recommended":   {"en": "recommended", "de": "empfohlen"},
	"edu.app.text":      {"en": `Use the automatic setup in the <a href="http://app.tum.sexy">TUM Campus App</a>. It installs a profile that checks the server certificate for you.`, "de": `Nutze die automatische Einrichtung in der <a href="http://app.tum.sexy">TUM Campus App</a>. Sie installiert ein Profil, das das Serverzertifikat für dich prüft.`},
	"edu.cat.title":     {"en": "No app? Use eduroam CAT", "de": "Keine App? Nimm eduroam CAT"},
	"edu.cat.text":      {"en": `Download the TUM profile from <a href="https://cat.eduroam.org/">eduroam CAT</a> and install it. Don’t join eduroam by just typing your username and password.`, "de": `Lade das TUM-Profil von <a href="https://cat.eduroam.org/">eduroam CAT</a> herunter und installiere es. Verbinde dich nicht einfach mit Benutzername und Passwort.`},
	"edu.why.title":     {"en": "Why this matters", "de": "Warum das wichtig ist"},
	"edu.why.text":      {"en": "Without the right profile, your device doesn’t check who it is talking to. Anyone can open a fake “eduroam” hotspot, and your device will hand over your login.", "de": "Ohne das richtige Profil prüft dein Gerät nicht, mit wem es spricht. Jede:r kann einen gefälschten „eduroam“-Hotspot aufmachen, und dein Gerät gibt deine Zugangsdaten preis."},
	"edu.further":       {"en": "Further reading", "de": "Weiterlesen"},
	"edu.lrz":           {"en": "LRZ: eduroam and CAT profile download", "de": "LRZ: eduroam und Download der CAT-Profile"},

	"js.pin":            {"en": "Pin {sub}.tum.sexy", "de": "{sub}.tum.sexy anpinnen"},
	"js.unpin":          {"en": "Unpin {sub}.tum.sexy", "de": "{sub}.tum.sexy lösen"},
	"js.pinned":         {"en": "Pinned {sub}.tum.sexy to the top", "de": "{sub}.tum.sexy oben angepinnt"},
	"js.unpinned":       {"en": "Unpinned {sub}.tum.sexy", "de": "{sub}.tum.sexy gelöst"},
	"js.matchOne":       {"en": "1 result. Press Enter to open it.", "de": "1 Treffer. Mit Enter öffnen."},
	"js.matchOneTouch":  {"en": "1 result.", "de": "1 Treffer."},
	"js.matchManyTouch": {"en": "{n} results.", "de": "{n} Treffer."},
	"js.matchMany":      {"en": "{n} results. Press Enter to open the first one.", "de": "{n} Treffer. Enter öffnet den ersten."},
	"js.countOf":        {"en": "{n} of {total}", "de": "{n} von {total}"},
	"js.themeLight":     {"en": "Switch to light theme", "de": "Zum hellen Design wechseln"},
	"js.themeDark":      {"en": "Switch to dark theme", "de": "Zum dunklen Design wechseln"},
}

// msg returns the message for key in lang. A missing key panics, so a typo fails at startup, not on a visitor.
func msg(lang, key string, args ...any) string {
	m, ok := messages[key][lang]
	if !ok {
		panic(fmt.Sprintf("i18n: no %q message for %q", lang, key))
	}
	if len(args) > 0 {
		return fmt.Sprintf(m, args...)
	}
	return m
}

// funcs are the template functions for one language.
func funcs(lang string) template.FuncMap {
	other := languages[0]
	if lang == other {
		other = languages[1]
	}
	return template.FuncMap{
		"lang":      func() string { return lang },
		"otherLang": func() string { return other },
		"t":         func(key string, args ...any) string { return msg(lang, key, args...) },
		// th is for catalogue strings that contain markup. Only messages above may reach it, never user input.
		"th": func(key string, args ...any) template.HTML { return template.HTML(msg(lang, key, args...)) },
		// section translates a section name, keeping names like "1. Semester" that need no translation.
		"section": func(name string) string {
			if m, ok := messages["section."+name][lang]; ok {
				return m
			}
			return name
		},
		"jsMessages": func() map[string]string {
			out := make(map[string]string)
			for key, byLang := range messages {
				if k, ok := strings.CutPrefix(key, "js."); ok {
					out[k] = byLang[lang]
				}
			}
			return out
		},
	}
}

// pickLanguage chooses the page language: ?lang= first, then the lang cookie it sets, then Accept-Language.
func pickLanguage(w http.ResponseWriter, r *http.Request) string {
	w.Header().Add("Vary", "Accept-Language, Cookie")
	if l := r.URL.Query().Get("lang"); supported(l) {
		http.SetCookie(w, &http.Cookie{Name: "lang", Value: l, Path: "/", MaxAge: 365 * 24 * 3600, SameSite: http.SameSiteLaxMode})
		return l
	}
	if c, err := r.Cookie("lang"); err == nil && supported(c.Value) {
		return c.Value
	}
	// Tags are taken in the order sent; browsers list them by preference.
	for _, tag := range strings.Split(r.Header.Get("Accept-Language"), ",") {
		tag, _, _ = strings.Cut(strings.TrimSpace(tag), ";")
		base, _, _ := strings.Cut(strings.ToLower(tag), "-")
		if supported(base) {
			return base
		}
	}
	return languages[0]
}

func supported(lang string) bool {
	for _, l := range languages {
		if l == lang {
			return true
		}
	}
	return false
}
