package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestEveryMessageHasEveryLanguage(t *testing.T) {
	for key, byLang := range messages {
		for _, lang := range languages {
			if byLang[lang] == "" {
				t.Errorf("message %q has no %s text", key, lang)
			}
		}
	}
}

func serve(req *http.Request) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	newSite().ServeHTTP(rec, req)
	return rec
}

func expectLanguage(t *testing.T, res *httptest.ResponseRecorder, lang string) {
	t.Helper()
	if want := `<html lang="` + lang + `">`; !strings.Contains(res.Body.String(), want) {
		t.Errorf("page is not %s", want)
	}
}

func TestPageIsEnglishByDefault(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "http://tum.sexy/", nil)

	expectLanguage(t, serve(req), "en")
}

func TestGermanBrowserGetsGermanPage(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "http://tum.sexy/", nil)
	req.Header.Set("Accept-Language", "de-DE,de;q=0.9,en;q=0.8")

	expectLanguage(t, serve(req), "de")
}

func TestFirstSupportedBrowserLanguageWins(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "http://tum.sexy/", nil)
	req.Header.Set("Accept-Language", "fr-FR,en;q=0.9,de;q=0.8") // fr is unsupported

	expectLanguage(t, serve(req), "en")
}

func TestLangCookieBeatsBrowserLanguage(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "http://tum.sexy/", nil)
	req.Header.Set("Accept-Language", "de-DE")
	req.AddCookie(&http.Cookie{Name: "lang", Value: "en"})

	expectLanguage(t, serve(req), "en")
}

func TestLangQueryBeatsCookie(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "http://tum.sexy/?lang=de", nil)
	req.AddCookie(&http.Cookie{Name: "lang", Value: "en"})

	expectLanguage(t, serve(req), "de")
}

func TestUnsupportedLangQueryIsIgnored(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "http://tum.sexy/?lang=fr", nil)
	req.Header.Set("Accept-Language", "de")

	expectLanguage(t, serve(req), "de")
}

func TestEduroamPageFollowsBrowserLanguage(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "http://tum.sexy/eduroam.php", nil)
	req.Header.Set("Accept-Language", "de")

	expectLanguage(t, serve(req), "de")
}

// Caches must not serve a German page to an English browser.
func TestPagesVaryOnAcceptLanguage(t *testing.T) {
	for _, path := range []string{"/", "/cats", "/eduroam.php"} {
		res := serve(httptest.NewRequest(http.MethodGet, "http://tum.sexy"+path, nil))

		if vary := res.Header().Get("Vary"); !strings.Contains(vary, "Accept-Language") {
			t.Errorf("GET tum.sexy%s: Vary is %q, want Accept-Language in it", path, vary)
		}
	}
}

func TestLangQuerySetsCookie(t *testing.T) {
	rec := httptest.NewRecorder()
	newSite().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "http://tum.sexy/?lang=de", nil))

	if c := rec.Header().Get("Set-Cookie"); !strings.HasPrefix(c, "lang=de") {
		t.Errorf("GET /?lang=de: Set-Cookie is %q, want lang=de", c)
	}
}
