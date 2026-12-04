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

func TestPageLanguage(t *testing.T) {
	s := newSite()
	tests := []struct {
		name, path, acceptLanguage, cookie, wantLang string
	}{
		{"default", "/", "", "", "en"},
		{"German browser", "/", "de-DE,de;q=0.9,en;q=0.8", "", "de"},
		{"first supported tag wins", "/", "fr-FR,en;q=0.9,de;q=0.8", "", "en"},
		{"cookie beats browser", "/", "de-DE", "en", "en"},
		{"query beats cookie", "/?lang=de", "en", "en", "de"},
		{"unsupported query is ignored", "/?lang=fr", "de", "", "de"},
		{"eduroam page", "/eduroam.php", "de", "", "de"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "http://tum.sexy"+tt.path, nil)
			if tt.acceptLanguage != "" {
				req.Header.Set("Accept-Language", tt.acceptLanguage)
			}
			if tt.cookie != "" {
				req.AddCookie(&http.Cookie{Name: "lang", Value: tt.cookie})
			}
			rec := httptest.NewRecorder()
			s.ServeHTTP(rec, req)

			if want := `<html lang="` + tt.wantLang + `">`; !strings.Contains(rec.Body.String(), want) {
				t.Errorf("GET %s: page is not %s", tt.path, want)
			}
			if vary := rec.Header().Get("Vary"); !strings.Contains(vary, "Accept-Language") {
				t.Errorf("GET %s: Vary is %q, want Accept-Language in it", tt.path, vary)
			}
		})
	}
}

func TestLangQuerySetsCookie(t *testing.T) {
	rec := httptest.NewRecorder()
	newSite().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "http://tum.sexy/?lang=de", nil))

	if c := rec.Header().Get("Set-Cookie"); !strings.HasPrefix(c, "lang=de") {
		t.Errorf("GET /?lang=de: Set-Cookie is %q, want lang=de", c)
	}
}
