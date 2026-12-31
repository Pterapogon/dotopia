package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"dotopia/api/internal/account"
	"dotopia/api/internal/dm"
)

type messageFixture struct {
	messageStore
	sent dm.Pair
}

func (f *messageFixture) SendDM(_ context.Context, p dm.Pair, body string) error {
	if _, err := dm.Body(body); err != nil {
		return err
	}
	f.sent = p
	return nil
}
func TestMessageAuthor(t *testing.T) {
	f := &messageFixture{}
	mux := http.NewServeMux()
	messages{store: f, current: fixtureSpaces().current}.endpoints(mux)
	for _, tc := range []struct {
		path, body, src string
		want            int
	}{
		{"/api/dm/2/3", `{"body":"hi","sender":9}`, origin, 400},
		{"/api/dm/2/3", `{"body":"hi"}`, "", 403},
		{"/api/dm/2/1", `{"body":"hi"}`, origin, 404},
		{"/api/dm/2/3/read", `{"through":0}`, origin, 400},
		{"/api/dm/2/3", `{"body":" "}`, origin, 400},
		{"/api/dm/2/3", `{"body":"hi"}`, origin, 201},
	} {
		r := httptest.NewRequest("POST", tc.path, strings.NewReader(tc.body))
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("Origin", tc.src)
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		if w.Code != tc.want {
			t.Fatal(tc, w.Code)
		}
	}
	if f.sent != (dm.Pair{Office: 2, Self: 1, Peer: 3}) {
		t.Fatal("sender")
	}
}
func TestDMRequiresAccount(t *testing.T) {
	mux := http.NewServeMux()
	messages{current: func(*http.Request) (account.User, error) { return account.User{}, account.ErrDenied }}.endpoints(mux)
	for _, path := range []string{"/api/dm", "/api/dm/1/2"} {
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != 401 {
			t.Fatal(path, w.Code)
		}
	}
}
