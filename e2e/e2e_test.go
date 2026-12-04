// Package e2e holds black-box HTTP tests for tum.sexy that work against any implementation.
// Run with E2E_BASE_URL=http://127.0.0.1:8080 go test ./... (skipped when unset, except in CI).
package e2e

import (
	"encoding/json"
	"fmt"
	"html"
	"io"
	"maps"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestMain(m *testing.M) {
	if os.Getenv("E2E_BASE_URL") == "" && os.Getenv("CI") != "" {
		fmt.Println("E2E_BASE_URL must be set in CI; refusing to skip every test")
		os.Exit(1)
	}
	os.Exit(m.Run())
}

type response struct {
	status      int
	contentType string
	location    string
	body        string
}

var client = &http.Client{
	Timeout: 10 * time.Second,
	// Redirects are what we test, so never follow them.
	CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
}

// request sends method+path to E2E_BASE_URL with host as the Host header, as a browser would for host.
func request(t *testing.T, method, host, path string) response {
	t.Helper()
	baseURL := os.Getenv("E2E_BASE_URL")
	if baseURL == "" {
		t.Skip("E2E_BASE_URL not set")
	}
	req, err := http.NewRequest(method, strings.TrimRight(baseURL, "/")+path, nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Host = host
	res, err := client.Do(req)
	if err != nil {
		t.Fatalf("%s %s%s: %v", method, host, path, err)
	}
	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatalf("%s %s%s: reading body: %v", method, host, path, err)
	}
	return response{res.StatusCode, res.Header.Get("Content-Type"), res.Header.Get("Location"), string(body)}
}

func get(t *testing.T, host, path string) response {
	t.Helper()
	return request(t, http.MethodGet, host, path)
}

func expectRedirect(t *testing.T, host, path, wantLocation string) {
	t.Helper()
	res := get(t, host, path)
	if res.status != http.StatusFound || res.location != wantLocation {
		t.Errorf("GET %s%s\n got: %d %s\nwant: 302 %s\n"+
			"Changed this route or synonym in redirect/routes.go? Update the expected URL or synonym pair in this test.",
			host, path, res.status, res.location, wantLocation)
	}
}

// getPage returns an HTML page with entities decoded and whitespace collapsed,
// so checks don't depend on template indentation or escaping style.
func getPage(t *testing.T, host, path string) string {
	t.Helper()
	res := get(t, host, path)
	if res.status != http.StatusOK || !strings.HasPrefix(res.contentType, "text/html") {
		t.Fatalf("GET %s%s: got %d %q, want 200 text/html", host, path, res.status, res.contentType)
	}
	return collapseSpaces(html.UnescapeString(res.body))
}

func collapseSpaces(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

// sectionHeading matches a front page section heading and captures its name.
var sectionHeading = regexp.MustCompile(`<h2 class="group-title">([^<]+)</h2>`)

// frontPageSection returns the entries under a section heading, up to the end of its list.
func frontPageSection(t *testing.T, page, heading string) string {
	t.Helper()
	_, section, found := strings.Cut(page, `<h2 class="group-title">`+heading+`</h2>`)
	if !found {
		t.Fatalf("front page has no section headed %q", heading)
	}
	section, _, _ = strings.Cut(section, "</ul>")
	return section
}

// entryHTML is how the front page lists a route, after getPage collapses whitespace.
func entryHTML(sub, description string) string {
	return `<a class="row-link" href="https://` + sub + `.tum.sexy"><span class="slug">` + sub +
		`<span class="tld">.tum.sexy</span></span><span class="desc" title="` + description + `">` + description + `</span></a>`
}

func readRepoFile(t *testing.T, path string) string {
	t.Helper()
	content, err := os.ReadFile(".." + path)
	if err != nil {
		t.Fatal(err)
	}
	return string(content)
}

// --- Redirects: one test per rule, with literal hosts and targets ---

func TestSubdomainRedirectsToTarget(t *testing.T) {
	// Example: hunger has a target and no moodle_id.
	expectRedirect(t, "hunger.tum.sexy", "/", "https://menu.tum.sexy/")
}

func TestRedirectDropsPathAndQuery(t *testing.T) {
	expectRedirect(t, "hunger.tum.sexy", "/some/path?x=1", "https://menu.tum.sexy/")
}

func TestRouteWithTargetAndMoodleIDRedirectsToTarget(t *testing.T) {
	// Example: ase has both a target and a moodle_id.
	expectRedirect(t, "ase.tum.sexy", "/",
		"https://campus.tum.de/tumonline/ee/ui/ca2/app/desktop/#/slc.tm.cp/student/courses/950840506")
}

func TestRouteWithOnlyMoodleIDRedirectsToMoodleCourse(t *testing.T) {
	// Example: aso has a moodle_id and no target.
	expectRedirect(t, "aso.tum.sexy", "/", "https://www.moodle.tum.de/course/view.php?id=104822")
}

func TestMPrefixRedirectsToMoodleCourse(t *testing.T) {
	// Example: ase has both a target and a moodle_id.
	expectRedirect(t, "mase.tum.sexy", "/", "https://www.moodle.tum.de/course/view.php?id=80385")
}

func TestMPrefixOnRouteWithoutMoodleIDFallsBackToTarget(t *testing.T) {
	// Example: hunger has a target and no moodle_id.
	expectRedirect(t, "mhunger.tum.sexy", "/", "https://menu.tum.sexy/")
}

func TestMPrefixOnOneLetterRoute(t *testing.T) {
	// Example: c (TUM Online) has a target and no moodle_id.
	expectRedirect(t, "mc.tum.sexy", "/", "https://campus.tum.de/tumonline/ee/ui/ca2/app/desktop/#/login")
}

func TestRouteStartingWithMIsNotAnMPrefix(t *testing.T) {
	// Example: ml (Machine Learning) is a route; it must not be read as m + synonym l (Livestreams).
	expectRedirect(t, "ml.tum.sexy", "/", "https://www.moodle.tum.de/course/view.php?id=68785")
}

func TestSynonymRedirectsLikeItsRoute(t *testing.T) {
	// Example: a is a synonym of artemis.
	expectRedirect(t, "a.tum.sexy", "/", "https://artemis.tum.de")
}

func TestUnknownSubdomainRedirectsHome(t *testing.T) {
	expectRedirect(t, "kjhdsfjkdfsgkjldsfgkjl.tum.sexy", "/", "https://tum.sexy/")
}

func TestUnknownSubdomainWithMPrefixRedirectsHome(t *testing.T) {
	expectRedirect(t, "mkjhdsfjkdfsgkjldsfgkjl.tum.sexy", "/", "https://tum.sexy/")
}

func TestForeignHostRedirectsHome(t *testing.T) {
	expectRedirect(t, "localhost", "/", "https://tum.sexy/")
}

// --- Synonyms: each must redirect exactly like the route it names ---

func TestEverySynonymRedirectsLikeItsRoute(t *testing.T) {
	// From synonyms in redirect/routes.go, minus roomfinder: it names another
	// synonym (finder), which isn't resolved, so it redirects home today.
	synonyms := []struct{ synonym, route string }{
		{"365", "semesterticket"}, {"a", "artemis"}, {"ada", "advalgs"}, {"afl", "automata"},
		{"ai", "ki"}, {"algebra", "algebra1"}, {"bs", "gbs"}, {"csd", "pride"},
		{"eidi1", "eidi"}, {"eidi2", "fpv"}, {"erap", "gra"}, {"erapra", "gra"},
		{"erapraktikum", "gra"}, {"ezs", "rts"}, {"finder", "nav"}, {"gdb", "db"},
		{"gpp", "pgdp"}, {"hsw", "wahl"}, {"info1", "eidi"}, {"info2", "fpv"},
		{"kino", "film"}, {"l", "live"}, {"la", "linalg"}, {"latex", "sharelatex"},
		{"match", "matching"}, {"navigatum", "nav"}, {"netz", "grnvs"}, {"np", "numprog"},
		{"pat", "pse"}, {"patterns", "pse"}, {"protein", "pp"}, {"queer", "diversity"},
		{"rooms", "room"}, {"schach", "chess"}, {"sem", "semantics"}, {"semantik", "semantics"},
		{"sp-ge", "ge-sp"}, {"sp-ma", "ma-sp"}, {"sv-gastaccount", "sv-gast"}, {"tex", "sharelatex"},
		{"ticket", "semesterticket"}, {"tumi", "esn"}, {"uml", "apollon"}, {"zoom", "conf"},
		{"zweidi", "fpv"},
	}
	for _, s := range synonyms {
		t.Run(s.synonym, func(t *testing.T) {
			route := get(t, s.route+".tum.sexy", "/")
			if route.status != http.StatusFound || route.location == "https://tum.sexy/" {
				t.Fatalf("route %s.tum.sexy: got %d %s, want a 302 to its target", s.route, route.status, route.location)
			}
			expectRedirect(t, s.synonym+".tum.sexy", "/", route.location)
		})
	}
}

func TestMPrefixOnSynonymRedirectsToMoodleCourse(t *testing.T) {
	// Example: bs is a synonym of gbs, which has a moodle_id.
	gbsMoodle := get(t, "mgbs.tum.sexy", "/")
	if !strings.HasPrefix(gbsMoodle.location, "https://www.moodle.tum.de/course/view.php?id=") {
		t.Fatalf("mgbs.tum.sexy: got %s, want a Moodle course", gbsMoodle.location)
	}
	expectRedirect(t, "mbs.tum.sexy", "/", gbsMoodle.location)
}

// --- Route table: json.tum.sexy, and every route in it ---

// fetchRoutes decodes json.tum.sexy; decoding into strings fails if any value is not a string.
func fetchRoutes(t *testing.T) map[string]map[string]string {
	t.Helper()
	res := get(t, "json.tum.sexy", "/")
	if res.status != http.StatusOK || !strings.HasPrefix(res.contentType, "application/json") {
		t.Fatalf("GET json.tum.sexy: got %d %q, want 200 application/json", res.status, res.contentType)
	}
	var routes map[string]map[string]string
	if err := json.Unmarshal([]byte(res.body), &routes); err != nil {
		t.Fatalf("GET json.tum.sexy: want an object of routes with string fields: %v", err)
	}
	return routes
}

func TestJSONEndpointServesEveryRoute(t *testing.T) {
	routes := fetchRoutes(t)

	if len(routes) < 170 {
		t.Errorf("got %d routes, want about 179 (as in redirect/routes.go)", len(routes))
	}
}

func TestJSONEntryOfTargetOnlyRouteHasNoMoodleID(t *testing.T) {
	hunger := fetchRoutes(t)["hunger"]

	if got := slices.Sorted(maps.Keys(hunger)); !slices.Equal(got, []string{"description", "target"}) {
		t.Errorf("hunger: got fields %v, want [description target]", got)
	}
}

func TestJSONEntryOfMoodleOnlyRouteHasNoTarget(t *testing.T) {
	aso := fetchRoutes(t)["aso"]

	if got := slices.Sorted(maps.Keys(aso)); !slices.Equal(got, []string{"description", "moodle_id"}) {
		t.Errorf("aso: got fields %v, want [description moodle_id]", got)
	}
	if aso["moodle_id"] != "104822" {
		t.Errorf("aso: got moodle_id %q, want \"104822\"", aso["moodle_id"])
	}
}

func TestEveryRouteHasDescriptionAndDestination(t *testing.T) {
	routes := fetchRoutes(t)
	for _, sub := range slices.Sorted(maps.Keys(routes)) {
		route := routes[sub]
		for field := range route {
			if field != "description" && field != "target" && field != "moodle_id" {
				t.Errorf("route %q: unexpected field %q", sub, field)
			}
		}
		if route["description"] == "" {
			t.Errorf("route %q in redirect/routes.go has no description", sub)
		}
		if route["target"] == "" && route["moodle_id"] == "" {
			t.Errorf("route %q in redirect/routes.go has neither target nor moodle_id", sub)
		}
	}
}

func TestEveryRouteRedirects(t *testing.T) {
	routes := fetchRoutes(t)
	for _, sub := range slices.Sorted(maps.Keys(routes)) {
		t.Run(sub, func(t *testing.T) {
			want := routes[sub]["target"]
			if want == "" {
				want = "https://www.moodle.tum.de/course/view.php?id=" + routes[sub]["moodle_id"]
			}
			expectRedirect(t, sub+".tum.sexy", "/", want)
		})
	}
}

// --- Front page ---

func TestFrontPageIsServedOnApex(t *testing.T) {
	page := getPage(t, "tum.sexy", "/")

	if !strings.Contains(page, "<title>tum.sexy | Fancy stuff related to TUM</title>") {
		t.Error("missing front page title")
	}
}

func TestFrontPageIsServedOnWww(t *testing.T) {
	page := getPage(t, "www.tum.sexy", "/")

	if !strings.Contains(page, "<title>tum.sexy | Fancy stuff related to TUM</title>") {
		t.Error("missing front page title")
	}
}

func TestIndexPhpServesFrontPage(t *testing.T) {
	page := getPage(t, "tum.sexy", "/index.php")

	if !strings.Contains(page, "<title>tum.sexy | Fancy stuff related to TUM</title>") {
		t.Error("missing front page title")
	}
}

func TestFrontPageLoadsStylesAndScripts(t *testing.T) {
	page := getPage(t, "tum.sexy", "/")

	for _, ref := range []string{
		`href="/css/site.css"`, `src="/js/pins.js"`, `src="/js/search.js"`, `src="/js/theme.js"`, `src="/js/i18n.js"`,
		`href="/favicon.png"`, `href="/opensearchdescription.xml"`,
	} {
		if !strings.Contains(page, ref) {
			t.Errorf("front page does not reference %s", ref)
		}
	}
}

func TestFrontPageHasElementsTheScriptsUse(t *testing.T) {
	page := getPage(t, "tum.sexy", "/")

	for _, id := range []string{`id="searchbox"`, `id="pins"`, `id="othersSection"`} {
		if !strings.Contains(page, id) {
			t.Errorf("front page has no element with %s", id)
		}
	}
}

func TestFrontPageSectionsAppearInOrder(t *testing.T) {
	page := getPage(t, "tum.sexy", "/")

	var headings []string
	for _, m := range sectionHeading.FindAllStringSubmatch(page, -1) {
		headings = append(headings, m[1])
	}

	// 6. Semester has no routes, so it is not shown.
	want := []string{"1. Semester", "2. Semester", "3. Semester", "4. Semester", "5. Semester",
		"General", "Electives", "Others"}
	if !slices.Equal(headings, want) {
		t.Errorf("section headings\n got: %q\nwant: %q", headings, want)
	}
}

func TestFrontPageListsHungerUnderSpecial(t *testing.T) {
	special := frontPageSection(t, getPage(t, "tum.sexy", "/"), "General")

	if !strings.Contains(special, entryHTML("hunger", "Mensa Speiseplan")) {
		t.Error("hunger.tum.sexy is not listed in the Special section, shown as General")
	}
}

func TestFrontPageListsRouteWithoutSectionUnderOthers(t *testing.T) {
	// Example: aso is in no section of redirect/routes.go.
	others := frontPageSection(t, getPage(t, "tum.sexy", "/"), "Others")

	if !strings.Contains(others, entryHTML("aso", "Applied Strategy and Organization")) {
		t.Error("aso.tum.sexy is not listed under Others")
	}
}

func TestOthersSectionCarriesTheIDTheSearchScriptToggles(t *testing.T) {
	page := getPage(t, "tum.sexy", "/")

	_, fromOthersID, found := strings.Cut(page, `id="othersSection"`)
	if !found {
		t.Fatal(`front page has no id="othersSection"`)
	}
	firstHeading, _, _ := strings.Cut(fromOthersID, "</h2>")
	if !strings.HasSuffix(firstHeading, ">Others") {
		t.Error(`id="othersSection" is not on the element that holds the Others heading`)
	}
}

func TestFrontPageListsEveryRoute(t *testing.T) {
	routes := fetchRoutes(t)
	page := getPage(t, "tum.sexy", "/")

	for _, sub := range slices.Sorted(maps.Keys(routes)) {
		entry := entryHTML(sub, collapseSpaces(routes[sub]["description"]))
		if !strings.Contains(page, entry) {
			t.Errorf("missing entry: %s", entry)
		}
	}
}

func TestRouteInASectionIsNotRepeatedUnderOthers(t *testing.T) {
	// Example: hunger is in the Special section.
	others := frontPageSection(t, getPage(t, "tum.sexy", "/"), "Others")

	if strings.Contains(others, "hunger.tum.sexy") {
		t.Error("hunger.tum.sexy is listed under Others although it is in Special")
	}
}

func TestEveryListedRouteHasPinButton(t *testing.T) {
	routes := fetchRoutes(t)
	page := getPage(t, "tum.sexy", "/")

	if pins := strings.Count(page, `class="pin-btn"`); pins < len(routes) {
		t.Errorf("got %d pin buttons, want one per route (%d)", pins, len(routes))
	}
}

func TestRouteDescriptionsAreHTMLEscaped(t *testing.T) {
	// Example: diversity's description contains "&".
	res := get(t, "tum.sexy", "/")

	if !strings.Contains(res.body, "Diversity &amp; Queer Referat") {
		t.Error(`"Diversity & Queer Referat" is not HTML-escaped as "Diversity &amp; Queer Referat"`)
	}
}

func TestFrontPageOffersCatsWithoutLoadingThem(t *testing.T) {
	page := getPage(t, "tum.sexy", "/")

	if !strings.Contains(page, `<a href="/cats">Gimme' cats!</a>`) {
		t.Error(`missing "Gimme' cats!" link to /cats`)
	}
	if strings.Contains(page, "cats.js") {
		t.Error("GET tum.sexy/ references cats.js, want no cats script")
	}
}

func TestCatsPathLoadsCats(t *testing.T) {
	page := getPage(t, "tum.sexy", "/cats")

	if !strings.Contains(page, `src="/js/cats.js"`) {
		t.Error("GET tum.sexy/cats does not load /js/cats.js")
	}
	if strings.Contains(page, `href="/cats"`) {
		t.Error(`GET tum.sexy/cats still shows the "Gimme' cats!" link`)
	}
}

func TestCatsQueryParameterLoadsCats(t *testing.T) {
	page := getPage(t, "tum.sexy", "/?cats=1")

	if !strings.Contains(page, `src="/js/cats.js"`) {
		t.Error("GET tum.sexy/?cats=1 does not load /js/cats.js")
	}
}

func TestCatsQueryParameterZeroDoesNotLoadCats(t *testing.T) {
	page := getPage(t, "tum.sexy", "/?cats=0")

	if strings.Contains(page, "cats.js") {
		t.Error("GET tum.sexy/?cats=0 references cats.js, want no cats script")
	}
}

// --- eduroam page ---

func TestEduroamSubdomainLeadsToEduroamPage(t *testing.T) {
	expectRedirect(t, "eduroam.tum.sexy", "/", "https://tum.sexy/eduroam.php")
}

func TestEduroamPage(t *testing.T) {
	page := getPage(t, "tum.sexy", "/eduroam.php")

	if !strings.Contains(page, "<title>tum.sexy | Configure eduroam Wifi</title>") {
		t.Error("missing eduroam page title")
	}
	if !strings.Contains(page, ">How to configure your eduroam securely</h1>") {
		t.Error("missing eduroam heading")
	}
	if !strings.Contains(page, `href="https://cat.eduroam.org/"`) {
		t.Error("missing link to eduroam CAT")
	}
}

// --- Static files ---

func TestAssetsAreServedUnchanged(t *testing.T) {
	assets := []struct{ path, contentType string }{
		{"/css/site.css", "text/css"},
		{"/fonts/inter.woff2", "font/woff2"},
		{"/js/cats.js", "javascript"},
		{"/js/pins.js", "javascript"},
		{"/js/search.js", "javascript"},
		{"/js/theme.js", "javascript"},
		{"/js/i18n.js", "javascript"},
		{"/img/clear-material.svg", "image/svg+xml"},
		{"/img/pin-material.svg", "image/svg+xml"},
		{"/favicon.png", "image/png"},
		{"/opensearchdescription.xml", "xml"},
		{"/pret/index.html", "text/html"},
		{"/pret/confetti.js", "javascript"},
		{"/pret/jquery.min.js", "javascript"},
		{"/pret/jquery-ui.min.js", "javascript"},
		{"/pret/sexipretschi.gif", "image/gif"},
		{"/pret/sounds/1.ogg", "ogg"},
		{"/pret/sounds/nyan.mp3", "audio/mpeg"},
	}
	for _, asset := range assets {
		t.Run(strings.TrimPrefix(asset.path, "/"), func(t *testing.T) {
			res := get(t, "tum.sexy", asset.path)
			want := readRepoFile(t, asset.path)

			if res.status != http.StatusOK {
				t.Fatalf("GET tum.sexy%s: status %d, want 200", asset.path, res.status)
			}
			if !strings.Contains(res.contentType, asset.contentType) {
				t.Errorf("GET tum.sexy%s: content type %q, want %q", asset.path, res.contentType, asset.contentType)
			}
			if res.body != want {
				t.Errorf("GET tum.sexy%s: got %d bytes, want the %d bytes of the file in the repo", asset.path, len(res.body), len(want))
			}
		})
	}
}

// Mirrors `tumsexy -healthcheck`, which Docker runs in the container: HEAD to localhost.
func TestHealthcheckRequestSucceeds(t *testing.T) {
	res := request(t, http.MethodHead, "localhost:80", "/img/pin-material.svg")

	if res.status != http.StatusOK {
		t.Errorf("HEAD localhost:80/img/pin-material.svg: status %d, want 200", res.status)
	}
}

// The front page links https://tum.sexy/pret without a trailing slash.
func TestPretWithoutSlashRedirectsToPretDirectory(t *testing.T) {
	res := get(t, "tum.sexy", "/pret")

	switch res.status {
	case http.StatusMovedPermanently, http.StatusFound, http.StatusTemporaryRedirect, http.StatusPermanentRedirect:
	default:
		t.Fatalf("GET tum.sexy/pret: status %d, want a redirect to /pret/", res.status)
	}
	location, err := url.Parse(res.location)
	if err != nil {
		t.Fatal(err)
	}
	if got := (&url.URL{Path: "/pret"}).ResolveReference(location).Path; got != "/pret/" {
		t.Errorf("GET tum.sexy/pret: redirects to %q, want /pret/", got)
	}
}

func TestPretDirectoryServesGame(t *testing.T) {
	res := get(t, "tum.sexy", "/pret/")

	if res.status != http.StatusOK {
		t.Fatalf("GET tum.sexy/pret/: status %d, want 200", res.status)
	}
	if res.body != readRepoFile(t, "/pret/index.html") {
		t.Error("GET tum.sexy/pret/: body is not pret/index.html")
	}
}

func TestUnknownPathIsNotFound(t *testing.T) {
	if res := get(t, "tum.sexy", "/nonexistent"); res.status != http.StatusNotFound {
		t.Errorf("GET tum.sexy/nonexistent: status %d, want 404", res.status)
	}
}

func TestUnknownAssetIsNotFound(t *testing.T) {
	if res := get(t, "tum.sexy", "/css/nonexistent.css"); res.status != http.StatusNotFound {
		t.Errorf("GET tum.sexy/css/nonexistent.css: status %d, want 404", res.status)
	}
}

// --- Internals must never reach visitors ---
// Markers only appear in the private file, so a 200 from e.g. an executed PHP file passes.

func TestServerCodeAndTemplatesAreNotServed(t *testing.T) {
	privateFiles := []struct{ path, marker string }{
		{"/.htaccess", "RewriteEngine"},
		{"/setup.php", "<?php"},
		{"/redirect/routes.php", "<?php"},
		{"/redirect/routes.go", "package redirect"},
		{"/tpl/layout.html", "{{block"},
		{"/tpl/main.twig", "{% include"},
		{"/tpl/start.twig", "{% for"},
		{"/tmp/", "compile"},
		{"/css/", "custom.css"},
	}
	for _, file := range privateFiles {
		t.Run(strings.TrimPrefix(file.path, "/"), func(t *testing.T) {
			res := get(t, "tum.sexy", file.path)

			if res.status == http.StatusOK && strings.Contains(res.body, file.marker) {
				t.Errorf("GET tum.sexy%s: 200 and body contains %q, want it hidden (403/404)", file.path, file.marker)
			}
		})
	}
}

func TestRepositoryFilesAreNotServed(t *testing.T) {
	repoFiles := []struct{ path, marker string }{
		{"/.git/config", "[core]"},
		{"/.git/HEAD", "ref:"},
		{"/.github/workflows/branches.yml", "jobs:"},
		{"/Dockerfile", "FROM "},
		{"/docker-compose.yml", "services:"},
		{"/composer.json", `"require"`},
		{"/composer.lock", "_readme"},
		{"/vendor/composer/installed.json", `"packages"`},
		{"/phpunit.xml", "<phpunit"},
		{"/tests/General/MainTest.php", "MainTest"},
		{"/go.mod", "module "},
		{"/main.go", "package main"},
	}
	for _, file := range repoFiles {
		t.Run(strings.TrimPrefix(file.path, "/"), func(t *testing.T) {
			res := get(t, "tum.sexy", file.path)

			if res.status == http.StatusOK && strings.Contains(res.body, file.marker) {
				t.Errorf("GET tum.sexy%s: 200 and body contains %q, want it hidden (403/404)", file.path, file.marker)
			}
		})
	}
}
