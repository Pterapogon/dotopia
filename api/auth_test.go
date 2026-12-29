package main

import (
	"dotopia/api/internal/account"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAuthInput(t *testing.T) {
	mux := http.NewServeMux()
	auth{service: &account.Service{}}.endpoints(mux)
	for _, tc := range []struct {
		action, source, media, body string
		want                        int
	}{
		{"login", "https://example.org", "application/json", "{}", 403},
		{"logout", "", "", "", 403},
		{"register", origin, "text/plain", "{}", 415},
		{"login", origin, "application/json", "{}{}", 400},
		{"login", origin, "application/json", strings.Repeat(" ", 4097) + "{}", 400},
		{"register", origin, "application/json", `{"role":"owner"}`, 400},
		{"register", origin, "application/json", "{}", 400},
		{"login", origin, "application/json", "{}", 401},
	} {
		r := httptest.NewRequest("POST", "/api/auth/"+tc.action, strings.NewReader(tc.body))
		r.Header.Set("Origin", tc.source)
		r.Header.Set("Content-Type", tc.media)
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		if w.Code != tc.want || w.Header().Get("Cache-Control") != "no-store" {
			t.Error(tc.action, w.Code)
		}
	}
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, httptest.NewRequest("GET", "/api/auth/me", nil))
	if w.Code != 401 {
		t.Error(w.Code)
	}
}

func TestSessionCookie(t *testing.T) {
	c := cookie(cookieName, "", 1)
	if !c.HttpOnly || !c.Secure || c.SameSite != http.SameSiteLaxMode || c.Path != "/" || c.Domain != "" {
		t.Fatal("unsafe cookie scope")
	}
}

func TestOfficeRequiresLogin(t *testing.T) {
	handler := routes(testPlan(), func(*http.Request) (Identity, error) { return Identity{}, account.ErrDenied })
	req := httptest.NewRequest("GET", origin+"/api/office", nil)
	req.Header.Set("Origin", origin)
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)
	if w.Code != 401 {
		t.Fatal(w.Code)
	}
}
