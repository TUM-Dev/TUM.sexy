package main

import (
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

// get serves GET path as a browser would send it to host.
func get(t *testing.T, host, path string) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	newSite().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "http://"+host+path, nil))
	return rec
}

func readRepoFile(t *testing.T, path string) string {
	t.Helper()
	content, err := os.ReadFile(strings.TrimPrefix(path, "/"))
	if err != nil {
		t.Fatal(err)
	}
	return string(content)
}

// --- Pages ---

func TestFrontPageRenders(t *testing.T) {
	rec := httptest.NewRecorder()
	newSite().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "http://tum.sexy/", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("GET tum.sexy/: got status %d, want %d", rec.Code, http.StatusOK)
	}
	if link := `href="https://hunger.tum.sexy"`; !strings.Contains(rec.Body.String(), link) {
		t.Errorf("GET tum.sexy/: got no %s", link)
	}
}

func TestFrontPageIsServedOnWww(t *testing.T) {
	res := get(t, "www.tum.sexy", "/")

	if res.Code != http.StatusOK || !strings.Contains(res.Body.String(), `href="https://hunger.tum.sexy"`) {
		t.Errorf("GET www.tum.sexy/: got %d, want 200 and the front page", res.Code)
	}
}

func TestHostWithPortAndCapitalsIsStillTheApex(t *testing.T) {
	res := get(t, "TUM.sexy:8080", "/")

	if res.Code != http.StatusOK || !strings.Contains(res.Body.String(), `href="https://hunger.tum.sexy"`) {
		t.Errorf("GET TUM.sexy:8080/: got %d, want 200 and the front page", res.Code)
	}
}

func TestIndexPhpRedirectsToFrontPageOnSubdomain(t *testing.T) {
	res := get(t, "hunger.tum.sexy", "/index.php")

	if res.Code != http.StatusMovedPermanently || res.Header().Get("Location") != "/" {
		t.Errorf("GET hunger.tum.sexy/index.php: got %d %s, want 301 /",
			res.Code, res.Header().Get("Location"))
	}
}

func TestIndexPhpRedirectPreservesQuery(t *testing.T) {
	res := get(t, "tum.sexy", "/index.php?cats=1")

	if res.Code != http.StatusMovedPermanently || res.Header().Get("Location") != "/?cats=1" {
		t.Errorf("GET tum.sexy/index.php?cats=1: got %d %s, want 301 /?cats=1",
			res.Code, res.Header().Get("Location"))
	}
}

func TestFrontPageDoesNotLoadCats(t *testing.T) {
	res := get(t, "tum.sexy", "/")

	if strings.Contains(res.Body.String(), "cats.js") {
		t.Error("GET tum.sexy/ references cats.js, want no cats script")
	}
}

func TestCatsPathLoadsCats(t *testing.T) {
	res := get(t, "tum.sexy", "/cats")

	if res.Code != http.StatusOK || !strings.Contains(res.Body.String(), `src="/js/cats.js?v=`) {
		t.Errorf("GET tum.sexy/cats: got %d, want 200 and a page that loads /js/cats.js", res.Code)
	}
}

func TestCatsQueryParameterLoadsCats(t *testing.T) {
	res := get(t, "tum.sexy", "/?cats=1")

	if !strings.Contains(res.Body.String(), `src="/js/cats.js?v=`) {
		t.Error("GET tum.sexy/?cats=1 does not load /js/cats.js")
	}
}

func TestCatsQueryParameterZeroDoesNotLoadCats(t *testing.T) {
	res := get(t, "tum.sexy", "/?cats=0")

	if strings.Contains(res.Body.String(), "cats.js") {
		t.Error("GET tum.sexy/?cats=0 references cats.js, want no cats script")
	}
}

func TestEduroamPhpRedirectsToCleanPath(t *testing.T) {
	res := get(t, "tum.sexy", "/eduroam.php")

	if res.Code != http.StatusMovedPermanently || res.Header().Get("Location") != "/eduroam" {
		t.Errorf("GET tum.sexy/eduroam.php: got %d %s, want 301 /eduroam",
			res.Code, res.Header().Get("Location"))
	}
}

func TestEduroamPage(t *testing.T) {
	res := get(t, "tum.sexy", "/eduroam")

	if res.Code != http.StatusOK || !strings.Contains(res.Body.String(), `href="https://cat.eduroam.org/"`) {
		t.Errorf("GET tum.sexy/eduroam: got %d, want 200 and a page linking eduroam CAT", res.Code)
	}
}

// --- Subdomains ---

func TestSubdomainRedirectsToTarget(t *testing.T) {
	res := get(t, "hunger.tum.sexy", "/")

	if res.Code != http.StatusFound || res.Header().Get("Location") != "https://menu.tum.sexy/" {
		t.Errorf("GET hunger.tum.sexy/\n got: %d %s\nwant: 302 https://menu.tum.sexy/",
			res.Code, res.Header().Get("Location"))
	}
}

// /cats is a page only on the apex; on a subdomain it is just another path to redirect.
func TestCatsPathOnSubdomainRedirectsToTarget(t *testing.T) {
	res := get(t, "hunger.tum.sexy", "/cats")

	if res.Code != http.StatusFound || res.Header().Get("Location") != "https://menu.tum.sexy/" {
		t.Errorf("GET hunger.tum.sexy/cats\n got: %d %s\nwant: 302 https://menu.tum.sexy/",
			res.Code, res.Header().Get("Location"))
	}
}

// --- Static files ---

func TestFileIsServedUnchanged(t *testing.T) {
	res := get(t, "tum.sexy", "/img/pin-material.svg")
	want := readRepoFile(t, "/img/pin-material.svg")

	if res.Code != http.StatusOK || res.Body.String() != want {
		t.Errorf("GET tum.sexy/img/pin-material.svg: got %d and %d bytes, want 200 and the %d bytes of the file in the repo",
			res.Code, res.Body.Len(), len(want))
	}
}

func TestFileIsServedOnSubdomain(t *testing.T) {
	res := get(t, "hunger.tum.sexy", "/favicon.png")
	want := readRepoFile(t, "/favicon.png")

	if res.Code != http.StatusOK || res.Body.String() != want {
		t.Errorf("GET hunger.tum.sexy/favicon.png: got %d %s, want 200 and the file in the repo",
			res.Code, res.Header().Get("Location"))
	}
}

func TestPretWithoutSlashRedirectsToPretDirectory(t *testing.T) {
	res := get(t, "tum.sexy", "/pret")

	if res.Code != http.StatusMovedPermanently || res.Header().Get("Location") != "/pret/" {
		t.Errorf("GET tum.sexy/pret\n got: %d %s\nwant: 301 /pret/", res.Code, res.Header().Get("Location"))
	}
}

func TestPretDirectoryServesGame(t *testing.T) {
	res := get(t, "tum.sexy", "/pret/")

	if res.Code != http.StatusOK || res.Body.String() != readRepoFile(t, "/pret/index.html") {
		t.Errorf("GET tum.sexy/pret/: got %d, want 200 and pret/index.html", res.Code)
	}
}

// http.FileServer would redirect this to /pret/.
func TestPretIndexHtmlIsServedWithoutRedirect(t *testing.T) {
	res := get(t, "tum.sexy", "/pret/index.html")

	if res.Code != http.StatusOK || res.Body.String() != readRepoFile(t, "/pret/index.html") {
		t.Errorf("GET tum.sexy/pret/index.html: got %d %s, want 200 and pret/index.html",
			res.Code, res.Header().Get("Location"))
	}
}

func TestDirectoryWithoutIndexIsNotListed(t *testing.T) {
	if res := get(t, "tum.sexy", "/css/"); res.Code != http.StatusNotFound {
		t.Errorf("GET tum.sexy/css/: status %d, want 404", res.Code)
	}
}

func TestUnknownPathIsNotFound(t *testing.T) {
	if res := get(t, "tum.sexy", "/nonexistent"); res.Code != http.StatusNotFound {
		t.Errorf("GET tum.sexy/nonexistent: status %d, want 404", res.Code)
	}
}

func TestServerCodeIsNotServed(t *testing.T) {
	if res := get(t, "tum.sexy", "/main.go"); res.Code != http.StatusNotFound {
		t.Errorf("GET tum.sexy/main.go: status %d, want 404", res.Code)
	}
}

func TestTemplatesAreNotServed(t *testing.T) {
	if res := get(t, "tum.sexy", "/tpl/layout.html"); res.Code != http.StatusNotFound {
		t.Errorf("GET tum.sexy/tpl/layout.html: status %d, want 404", res.Code)
	}
}

// --- Healthcheck ---

func TestHealthcheckPassesWhileSiteIsServed(t *testing.T) {
	srv := httptest.NewServer(newSite())
	defer srv.Close()

	if err := checkHealth(srv.Listener.Addr().String()); err != nil {
		t.Errorf("checkHealth: %v, want nil", err)
	}
}

// Docker runs the healthcheck with the default -addr, :80.
func TestHealthcheckWithoutHostChecksLocalhost(t *testing.T) {
	srv := httptest.NewServer(newSite())
	defer srv.Close()
	_, port, _ := net.SplitHostPort(srv.Listener.Addr().String())

	if err := checkHealth(":" + port); err != nil {
		t.Errorf("checkHealth(%q): %v, want nil", ":"+port, err)
	}
}

func TestHealthcheckFailsWhenNothingListens(t *testing.T) {
	srv := httptest.NewServer(newSite())
	addr := srv.Listener.Addr().String()
	srv.Close()

	if err := checkHealth(addr); err == nil {
		t.Error("checkHealth on a closed port: nil, want an error")
	}
}

func TestHealthcheckFailsOnErrorStatus(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	if err := checkHealth(srv.Listener.Addr().String()); err == nil {
		t.Error("checkHealth on a server answering 500: nil, want an error")
	}
}

func serve(req *http.Request) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	newSite().ServeHTTP(rec, req)
	return rec
}
