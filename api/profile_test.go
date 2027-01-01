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

type avatarStore struct {
	catalog
	changes []account.Avatar
}

func (s *avatarStore) SaveAvatar(_ context.Context, id int64, a account.Avatar) error {
	if id != 1 {
		return account.ErrDenied
	}
	s.changes = append(s.changes, a)
	return nil
}
func TestAvatarProfile(t *testing.T) {
	s := fixtureSpaces()
	store := &avatarStore{}
	s.store = store
	mux := http.NewServeMux()
	s.endpoints(mux)
	for _, tc := range []struct {
		body, actor, src string
		want             int
	}{
		{`{"pet":"cat"}`, "1", origin, 204},
		{`{"avatarColor":"sky"}`, "1", origin, 204},
		{`{"pet":"cat"}`, "2", origin, 403},
		{`{"pet":"cat"}`, "", origin, 403},
		{`{"pet":"cat"}`, "1", "", 403},
		{`{"pet":"unknown"}`, "1", origin, 400},
		{`{"pet":"cat","id":2}`, "1", origin, 400},
	} {
		r := httptest.NewRequest("POST", "/api/profile/avatar", strings.NewReader(tc.body))
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("Origin", tc.src)
		r.Header.Set("X-Dotopia-User", tc.actor)
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		if w.Code != tc.want {
			t.Fatal(tc, w.Code)
		}
	}
	if len(store.changes) != 2 {
		t.Fatal("unexpected writes")
	}
}

func TestRestoreAvatarInEveryRoom(t *testing.T) {
	s := fixtureSpaces()
	a := account.Avatar{Pet: "cat", AvatarColor: "sky"}
	s.current = func(*http.Request) (account.User, error) { return account.User{ID: 1, Avatar: a}, nil }
	for _, room := range []string{"", "2", "3"} {
		r := httptest.NewRequest("GET", "/", nil)
		r.SetPathValue("room", room)
		identity, err := s.verify(r)
		if err != nil || identity.Avatar != a {
			t.Fatal(room, err)
		}
	}
	o := newOffice(testPlan())
	o.joinAs(Identity{Guest: true})
	o.updatePresence(1, presenceUpdate{Pet: "cat"})
	o.refreshIdentity(1, Identity{Guest: true})
	if playerFor(t, o, 1, 1).Pet != "cat" {
		t.Fatal("guest choice lost")
	}
	o.joinAs(Identity{})
	o.refreshIdentity(2, Identity{Avatar: a})
	if playerFor(t, o, 1, 2).Avatar != a {
		t.Fatal("other session not refreshed")
	}
}
