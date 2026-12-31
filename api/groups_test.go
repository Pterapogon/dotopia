package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"dotopia/api/internal/account"
	"dotopia/api/internal/space"
)

type groupFixture struct{ groupStore }

func (groupFixture) PostGroup(_ context.Context, actor, id int64, _ string) ([]int64, error) {
	if actor != 1 || id != 7 {
		return nil, space.ErrDenied
	}
	return []int64{1, 2}, nil
}

func TestGroupNotifications(t *testing.T) {
	h := &inboxUpdates{}
	m := messages{groups: groupFixture{}, current: fixtureSpaces().current, updates: h}
	mux := http.NewServeMux()
	m.endpoints(mux)
	member, stop := h.subscribe(2)
	defer stop()
	other, leave := h.subscribe(3)
	defer leave()
	<-member
	<-other
	for _, tc := range []struct {
		path, src, body string
		want            int
	}{
		{"/7", "", `{"body":"a"}`, 403},
		{"/7", origin, `{"sender":2,"body":"a"}`, 400},
		{"/7/members", origin, `{"target":3}`, 400},
		{"/8", origin, `{"body":"a"}`, 404},
		{"/7", origin, `{"body":"a"}`, 204},
	} {
		r := httptest.NewRequest("POST", "/api/groups"+tc.path, strings.NewReader(tc.body))
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("Origin", tc.src)
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		if w.Code != tc.want || len(other) != 0 || (len(member) > 0) != (tc.want == 204) {
			t.Fatal(tc, w.Code)
		}
	}
	m.current = func(*http.Request) (account.User, error) { return account.User{}, account.ErrDenied }
	guest := http.NewServeMux()
	m.endpoints(guest)
	for _, path := range []string{"/api/groups", "/api/groups/7"} {
		w := httptest.NewRecorder()
		guest.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != 401 {
			t.Fatal(w.Code)
		}
	}
}
