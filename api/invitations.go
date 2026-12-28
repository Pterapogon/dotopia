package main

import (
	"crypto/rand"
	"encoding/json"
	"io"
	"mime"
	"net/http"

	"dotopia/api/internal/space"
)

func readPost(w http.ResponseWriter, r *http.Request, input any) bool {
	w.Header().Set("Cache-Control", "no-store")
	if r.Header.Get("Origin") != origin {
		w.WriteHeader(http.StatusForbidden)
		return false
	}
	if media, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type")); media != "application/json" {
		w.WriteHeader(415)
		return false
	}
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096))
	d.DisallowUnknownFields()
	if d.Decode(input) != nil || d.Decode(new(any)) != io.EOF {
		w.WriteHeader(400)
		return false
	}
	return true
}

func respond(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(value)
}

func (s spaces) invite(w http.ResponseWriter, r *http.Request) {
	var scope space.Scope
	if !readPost(w, r, &scope) {
		return
	}
	u, err := s.current(r)
	if err != nil {
		authFailure(w, err)
		return
	}
	link := rand.Text()
	if err := s.store.Invite(r.Context(), u.ID, scope, link); err != nil {
		spaceFailure(w, err)
		return
	}
	respond(w, 201, map[string]string{"url": origin + "/#invite=" + link})
}

const guestCookie = "__Host-dotopia-guest"

func (s spaces) apply(w http.ResponseWriter, r *http.Request) {
	var input struct{ Link, Name string }
	if !readPost(w, r, &input) {
		return
	}
	guest := rand.Text()
	if err := s.store.Apply(r.Context(), input.Link, guest, input.Name); err != nil {
		spaceFailure(w, err)
		return
	}
	http.SetCookie(w, cookie(guestCookie, guest, int(space.InviteLifetime.Seconds())))
	w.WriteHeader(204)
}

func (s spaces) pending(w http.ResponseWriter, r *http.Request) {
	user, err := s.current(r)
	if err != nil {
		authFailure(w, err)
		return
	}
	requests, err := s.store.Pending(r.Context(), user.ID)
	if err != nil {
		spaceFailure(w, err)
		return
	}
	respond(w, 200, requests)
}

func (s spaces) decide(w http.ResponseWriter, r *http.Request) {
	var input struct{ Approve *bool }
	if !readPost(w, r, &input) {
		return
	}
	if input.Approve == nil {
		w.WriteHeader(400)
		return
	}
	user, err := s.current(r)
	if err != nil {
		authFailure(w, err)
		return
	}
	id, err := pathID(r, "id")
	if err != nil {
		spaceFailure(w, err)
		return
	}
	if err := s.store.Decide(r.Context(), user.ID, id, *input.Approve); err != nil {
		spaceFailure(w, err)
		return
	}
	w.WriteHeader(204)
}

const guestSocket = "GET /api/guest/rooms/{room}/socket"

func guestOf(r *http.Request) string {
	c, err := r.Cookie(guestCookie)
	if err != nil {
		return ""
	}
	return c.Value
}

func (s spaces) visit(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	v, err := s.store.Visit(r.Context(), guestOf(r), 0)
	if err != nil {
		spaceFailure(w, err)
		return
	}
	respond(w, 200, v)
}
