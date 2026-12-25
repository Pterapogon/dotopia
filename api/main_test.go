package main

import (
	"net/http/httptest"
	"testing"
)

func TestHealth(t *testing.T) {
	handler := routes(testPlan())
	for method, want := range map[string]int{"GET": 200, "POST": 405} {
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, httptest.NewRequest(method, "/api/health", nil))
		if w.Code != want {
			t.Errorf("%s: got %d, want %d", method, w.Code, want)
		}
		if method == "GET" && (w.Body.String() != `{"status":"ok"}` || w.Header().Get("Content-Type") != "application/json") {
			t.Error("unexpected health response", w)
		}
	}
}
