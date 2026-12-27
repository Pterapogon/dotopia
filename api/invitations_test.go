package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRejectGuestInput(t *testing.T) {
	mux := http.NewServeMux()
	fixtureSpaces().endpoints(mux)
	for _, tc := range []struct {
		path, src, body string
		want            int
	}{
		{"/api/guest/apply", "", "{}", 403},
		{"/api/guest/apply", origin, `{"approved":true}`, 400},
		{"/api/invitations/1/decision", origin, "{}", 400},
		{"/api/invitations/1/decision", origin, `{"approve":true,"host":1}`, 400},
	} {
		r := httptest.NewRequest("POST", tc.path, strings.NewReader(tc.body))
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("Origin", tc.src)
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		if w.Code != tc.want {
			t.Error(tc.path, w.Code)
		}
	}
}
