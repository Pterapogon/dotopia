package main

import (
	"context"
	"dotopia/api/internal/account"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type profileStore struct {
	catalog
	id   int64
	name string
}

func (p *profileStore) SaveDisplayName(_ context.Context, id int64, name string) error {
	p.id = id
	p.name = name
	return nil
}

func TestProfile(t *testing.T) {
	p := &profileStore{}
	s := fixtureSpaces()
	s.store = p
	mux := http.NewServeMux()
	s.endpoints(mux)
	for _, tc := range []struct {
		body, src string
		want      int
	}{
		{`{"displayName":"  星  "}`, origin, 200},
		{`{"displayName":"a","id":5}`, origin, 400},
		{`{"displayName":" "}`, origin, 400},
		{`{"displayName":"a"}`, "", 403},
		{`{}`, origin, 400},
	} {
		r := httptest.NewRequest("POST", "/api/profile", strings.NewReader(tc.body))
		r.Header.Set("Origin", tc.src)
		r.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		if w.Code != tc.want || p.id != 1 || p.name != "星" {
			t.Fatal(tc, w.Code)
		}
	}
	s.current = func(*http.Request) (account.User, error) { return account.User{}, account.ErrDenied }
	r := httptest.NewRequest("POST", "/api/profile", strings.NewReader(`{"displayName":"a"}`))
	r.Header.Set("Origin", origin)
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	s.profile(w, r)
	if w.Code != 401 || p.name != "星" {
		t.Fatal("anonymous update")
	}
}
