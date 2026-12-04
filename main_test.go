package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestFrontPageRenders(t *testing.T) {
	rec := httptest.NewRecorder()
	newSite().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "http://tum.sexy/", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("GET tum.sexy/: got status %d, want %d", rec.Code, http.StatusOK)
	}
	if link := `<a href="https://hunger.tum.sexy">`; !strings.Contains(rec.Body.String(), link) {
		t.Errorf("GET tum.sexy/: got no %s", link)
	}
}
