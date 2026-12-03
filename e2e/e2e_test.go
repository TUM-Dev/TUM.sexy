// Package e2e holds black-box HTTP tests for tum.sexy that work against any implementation.
// Run with E2E_BASE_URL=http://127.0.0.1:8080 go test ./... (skipped when unset).
package e2e

import (
	"encoding/json"
	"html"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const (
	home      = "https://tum.sexy/"
	moodleURL = "https://www.moodle.tum.de/course/view.php?id="
)

var client = &http.Client{
	Timeout: 10 * time.Second,
	// Redirects are what we test, so never follow them.
	CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
}

type response struct {
	status      int
	contentType string
	location    string
	body        []byte
}

// get requests path from the server under test, sending host as the Host header.
func get(t *testing.T, host, path string) response {
	t.Helper()
	return do(t, http.MethodGet, host, path)
}

func do(t *testing.T, method, host, path string) response {
	t.Helper()
	base := os.Getenv("E2E_BASE_URL")
	if base == "" {
		t.Skip("E2E_BASE_URL not set")
	}
	req, err := http.NewRequest(method, strings.TrimRight(base, "/")+path, nil)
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
	return response{res.StatusCode, res.Header.Get("Content-Type"), res.Header.Get("Location"), body}
}

type route struct {
	Description string `json:"description"`
	Target      string `json:"target"`
	MoodleID    string `json:"moodle_id"`
}

// routes fetches the route table from json.tum.sexy. Expected redirects are
// derived from it, so the tests keep passing when contributors edit targets.
func routes(t *testing.T) map[string]route {
	t.Helper()
	res := get(t, "json.tum.sexy", "/")
	if res.status != http.StatusOK {
		t.Fatalf("json.tum.sexy: status %d, want 200", res.status)
	}
	var rs map[string]route
	if err := json.Unmarshal(res.body, &rs); err != nil {
		t.Fatalf("json.tum.sexy: invalid JSON: %v", err)
	}
	return rs
}

// target is where <sub>.tum.sexy should go: the target, else the Moodle course.
func (r route) target() string {
	if r.Target != "" {
		return r.Target
	}
	return moodleURL + r.MoodleID
}

// moodle is where m<sub>.tum.sexy should go: the Moodle course, else the target.
func (r route) moodle() string {
	if r.MoodleID != "" {
		return moodleURL + r.MoodleID
	}
	return r.Target
}

func expectRedirect(t *testing.T, host, path, want string) {
	t.Helper()
	res := get(t, host, path)
	if res.status != http.StatusFound || res.location != want {
		t.Errorf("GET %s%s: got %d %q, want 302 %q", host, path, res.status, res.location, want)
	}
}

func TestJSONEndpoint(t *testing.T) {
	res := get(t, "json.tum.sexy", "/")
	if !strings.HasPrefix(res.contentType, "application/json") {
		t.Errorf("content type %q, want application/json", res.contentType)
	}
	rs := routes(t)
	if len(rs) < 50 {
		t.Fatalf("only %d routes, expected the full table", len(rs))
	}
	for sub, r := range rs {
		if r.Description == "" {
			t.Errorf("route %q has no description", sub)
		}
		if r.Target == "" && r.MoodleID == "" {
			t.Errorf("route %q has neither target nor moodle_id", sub)
		}
	}
}

// TestEveryRoute checks each route in the table and the subdomain prefixes
// that resolve to it.
func TestEveryRoute(t *testing.T) {
	for sub, r := range routes(t) {
		expectRedirect(t, sub+".tum.sexy", "/", r.target())
		expectRedirect(t, "www."+sub+".tum.sexy", "/", r.target())
		// Deprecated "<type>.<sub>" form: "m" selects Moodle, anything else is ignored.
		expectRedirect(t, "m."+sub+".tum.sexy", "/", r.moodle())
		expectRedirect(t, "tutor."+sub+".tum.sexy", "/", r.target())
	}
}

// TestRedirectRules pins one example of each resolution rule.
func TestRedirectRules(t *testing.T) {
	rs := routes(t)
	lookup := func(sub string) route {
		r, ok := rs[sub]
		if !ok {
			t.Fatalf("route %q used by this test no longer exists; pick another", sub)
		}
		return r
	}
	cases := []struct {
		name, host, path, want string
	}{
		{"plain route", "hunger.tum.sexy", "/", lookup("hunger").target()},
		{"path and query are dropped", "hunger.tum.sexy", "/some/path?x=1", lookup("hunger").target()},
		{"route with target and moodle_id prefers target", "theo.tum.sexy", "/", lookup("theo").target()},
		{"moodle-only route", "3dui.tum.sexy", "/", lookup("3dui").moodle()},
		{"m prefix goes to Moodle", "mgbs.tum.sexy", "/", lookup("gbs").moodle()},
		{"m prefix on moodle-only route", "m3dui.tum.sexy", "/", lookup("3dui").moodle()},
		{"m prefix without moodle_id falls back to target", "madlr.tum.sexy", "/", lookup("adlr").target()},
		{"route starting with m is not an m prefix", "ml.tum.sexy", "/", lookup("ml").target()},
		{"single m is a route", "m.tum.sexy", "/", lookup("m").target()},
		{"mm is the m prefix on route m", "mm.tum.sexy", "/", lookup("m").moodle()},
		{"synonym", "bs.tum.sexy", "/", lookup("gbs").target()},
		{"m prefix on synonym", "mbs.tum.sexy", "/", lookup("gbs").moodle()},
		{"route pointing back at the site", "eduroam.tum.sexy", "/", home + "eduroam.php"},
		{"unknown subdomain", "kjhdsfjkdfsgkjldsfgkjl.tum.sexy", "/", home},
		{"unknown subdomain with m prefix", "mkjhdsfjkdfsgkjldsfgkjl.tum.sexy", "/", home},
		{"unknown host", "localhost", "/", home},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) { expectRedirect(t, c.host, c.path, c.want) })
	}
}

func TestFrontPage(t *testing.T) {
	rs := routes(t)
	for _, host := range []string{"tum.sexy", "www.tum.sexy"} {
		for _, path := range []string{"/", "/index.php"} {
			res := get(t, host, path)
			if res.status != http.StatusOK || !strings.HasPrefix(res.contentType, "text/html") {
				t.Fatalf("GET %s%s: %d %q, want 200 text/html", host, path, res.status, res.contentType)
			}
			body := html.UnescapeString(string(res.body))
			for _, want := range []string{"<title>tum.sexy | Fancy stuff related to TUM</title>", "<h4>Others</h4>", `id="searchbox"`} {
				if !strings.Contains(body, want) {
					t.Errorf("GET %s%s: missing %q", host, path, want)
				}
			}
			// Every route is listed, either in its section or under Others.
			for sub, r := range rs {
				link := `<a href="https://` + sub + `.tum.sexy">` + sub + `.tum.sexy</a>`
				if !strings.Contains(body, r.Description+" — "+link) {
					t.Errorf("GET %s%s: route %q not listed as %q", host, path, sub, r.Description+" — "+link)
				}
			}
		}
	}
}

func TestCats(t *testing.T) {
	cases := []struct {
		path string
		cats bool
	}{
		{"/", false},
		{"/?cats=0", false},
		{"/?cats=1", true},
		{"/?cats=", true},
		{"/cats", true},
	}
	for _, c := range cases {
		res := get(t, "tum.sexy", c.path)
		if res.status != http.StatusOK {
			t.Errorf("GET %s: status %d", c.path, res.status)
			continue
		}
		body := string(res.body)
		if got := strings.Contains(body, `src="/js/cats.js"`); got != c.cats {
			t.Errorf("GET %s: cats script included = %v, want %v", c.path, got, c.cats)
		}
		if got := strings.Contains(body, `href="/cats"`); got == c.cats {
			t.Errorf("GET %s: \"Gimme' cats!\" link shown = %v, want %v", c.path, got, !c.cats)
		}
	}
}

func TestEduroamPage(t *testing.T) {
	res := get(t, "tum.sexy", "/eduroam.php")
	if res.status != http.StatusOK || !strings.HasPrefix(res.contentType, "text/html") {
		t.Fatalf("status %d %q, want 200 text/html", res.status, res.contentType)
	}
	for _, want := range []string{"<title>tum.sexy | Configure eduroam Wifi</title>", "How to configure your eduroam securely"} {
		if !strings.Contains(string(res.body), want) {
			t.Errorf("missing %q", want)
		}
	}
}

// TestStaticFiles checks that public assets are served unchanged, with a
// usable content type, on the main domain and on any other host.
func TestStaticFiles(t *testing.T) {
	files := []struct{ path, contentType string }{
		{"/css/custom.css", "text/css"},
		{"/css/normalize.css", "text/css"},
		{"/css/skeleton.css", "text/css"},
		{"/js/pins.js", "javascript"},
		{"/js/staticsearch.js", "javascript"},
		{"/js/cats.js", "javascript"},
		{"/img/pin-material.svg", "image/svg+xml"},
		{"/img/clear-material.svg", "image/svg+xml"},
		{"/favicon.png", "image/png"},
		{"/opensearchdescription.xml", "xml"},
		{"/pret/index.html", "text/html"},
		{"/pret/confetti.js", "javascript"},
		{"/pret/jquery.min.js", "javascript"},
		{"/pret/jquery-ui.min.js", "javascript"},
		{"/pret/sexipretschi.gif", "image/gif"},
		{"/pret/sounds/1.ogg", "audio/ogg"},
		{"/pret/sounds/nyan.mp3", "audio/mpeg"},
	}
	// The Docker healthcheck fetches an asset from localhost, so assets
	// must be served on every host, not only on tum.sexy.
	hosts := []string{"tum.sexy", "hunger.tum.sexy", "localhost:80"}
	for _, f := range files {
		want, err := os.ReadFile(filepath.Join("..", filepath.FromSlash(f.path)))
		if err != nil {
			t.Fatal(err)
		}
		for _, host := range hosts {
			res := get(t, host, f.path)
			if res.status != http.StatusOK {
				t.Errorf("GET %s%s: status %d, want 200", host, f.path, res.status)
				continue
			}
			if !strings.Contains(res.contentType, f.contentType) {
				t.Errorf("GET %s%s: content type %q, want %q", host, f.path, res.contentType, f.contentType)
			}
			if string(res.body) != string(want) {
				t.Errorf("GET %s%s: body differs from the file in the repo", host, f.path)
			}
		}
	}
}

// The Docker healthcheck runs `wget --spider`, which sends HEAD to localhost.
func TestHealthcheck(t *testing.T) {
	if res := do(t, http.MethodHead, "localhost:80", "/img/pin-material.svg"); res.status != http.StatusOK {
		t.Errorf("HEAD localhost:80/img/pin-material.svg: status %d, want 200", res.status)
	}
}

func TestPretGame(t *testing.T) {
	res := get(t, "tum.sexy", "/pret")
	if res.status != http.StatusMovedPermanently {
		t.Fatalf("GET /pret: status %d, want 301 to /pret/", res.status)
	}
	loc, err := url.Parse(res.location)
	if err != nil {
		t.Fatal(err)
	}
	if got := (&url.URL{Path: "/pret"}).ResolveReference(loc).Path; got != "/pret/" {
		t.Errorf("GET /pret: redirects to %q, want /pret/", got)
	}
	res = get(t, "tum.sexy", "/pret/")
	want, err := os.ReadFile("../pret/index.html")
	if err != nil {
		t.Fatal(err)
	}
	if res.status != http.StatusOK || string(res.body) != string(want) {
		t.Errorf("GET /pret/: status %d, want 200 with pret/index.html", res.status)
	}
}

func TestNotFound(t *testing.T) {
	for _, path := range []string{"/nonexistent", "/css/nonexistent.css"} {
		if res := get(t, "tum.sexy", path); res.status != http.StatusNotFound {
			t.Errorf("GET %s: status %d, want 404", path, res.status)
		}
	}
}

// Markers only appear in the private file, so a 200 with an empty or unrelated body
// (e.g. a PHP file that executed) passes.
func TestInternalFilesNotServed(t *testing.T) {
	files := []struct{ path, marker string }{
		{"/.git/config", "[core]"},
		{"/.git/HEAD", "ref:"},
		{"/.htaccess", "RewriteEngine"},
		{"/Dockerfile", "FROM "},
		{"/docker-compose.yml", "services:"},
		{"/composer.json", `"require"`},
		{"/composer.lock", "_readme"},
		{"/vendor/composer/installed.json", `"packages"`},
		{"/setup.php", "<?php"},
		{"/redirect/routes.php", "<?php"},
		{"/tests/General/MainTest.php", "MainTest"},
		{"/tpl/main.twig", "{% include"},
		{"/tmp/", "Index of"},
		{"/css/", "Index of"},
	}
	for _, f := range files {
		for _, host := range []string{"tum.sexy", "hunger.tum.sexy"} {
			res := get(t, host, f.path)
			if res.status == http.StatusOK && strings.Contains(string(res.body), f.marker) {
				t.Errorf("GET %s%s: served (status 200, contains %q)", host, f.path, f.marker)
			}
		}
	}
}
