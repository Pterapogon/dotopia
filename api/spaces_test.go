package main

import (
	"context"
	"dotopia/api/internal/account"
	"dotopia/api/internal/space"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type fixture struct{ catalog }

func (fixture) CanEnter(_ context.Context, user, room int64) error {
	if user == 1 && (room == 2 || room == 3) {
		return nil
	}
	return space.ErrDenied
}
func fixtureSpaces() spaces {
	return spaces{store: fixture{}, current: func(*http.Request) (account.User, error) { return account.User{ID: 1}, nil }}
}
func TestRoomSeparation(t *testing.T) {
	dir := fixtureSpaces()
	handler := routes(testPlan(), dir.verify)
	server := httptest.NewServer(handler)
	defer server.Close()
	a := connectPath(t, server, "/api/rooms/2/socket")
	receive(t, a)
	b := connectPath(t, server, "/api/rooms/3/socket")
	if len(receive(t, b).Players) != 1 {
		t.Fatal("visible across rooms")
	}
	c := connectPath(t, server, "/api/rooms/2/socket")
	if len(receive(t, c).Players) != 2 || len(receive(t, a).Players) != 2 {
		t.Fatal("same room mismatch")
	}
	for _, id := range []string{"0", "9", "bad"} {
		r := httptest.NewRequest("GET", "/api/rooms/"+id+"/socket", nil)
		r.Header.Set("Origin", origin)
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		if w.Code != 404 {
			t.Error(id, w.Code)
		}
	}
}
func TestRejectSpaceInputs(t *testing.T) {
	mux := http.NewServeMux()
	fixtureSpaces().endpoints(mux)
	for _, tc := range []struct {
		path, body, src string
		want            int
	}{
		{"/api/offices", "{}", "", 403},
		{"/api/offices/0/floors", "{}", origin, 404},
		{"/api/offices/1/floors/bad/rooms", "{}", origin, 404},
		{"/api/offices", `{"role":"owner"}`, origin, 400},
	} {
		r := httptest.NewRequest("POST", tc.path, strings.NewReader(tc.body))
		r.Header.Set("Origin", tc.src)
		r.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		if w.Code != tc.want {
			t.Error(tc, w.Code)
		}
	}
}

func TestRejectAdminInputs(t *testing.T) {
	mux := http.NewServeMux()
	fixtureSpaces().endpoints(mux)
	for _, method := range []string{"PUT", "DELETE"} {
		for _, tc := range []struct {
			target, src string
			want        int
		}{{"1", "", 403}, {"1", "https://example.invalid", 403}, {"0", origin, 404}} {
			r := httptest.NewRequest(method, "/api/offices/1/admins/"+tc.target, nil)
			r.Header.Set("Origin", tc.src)
			w := httptest.NewRecorder()
			mux.ServeHTTP(w, r)
			if w.Code != tc.want {
				t.Error(method, tc, w.Code)
			}
		}
	}
}
