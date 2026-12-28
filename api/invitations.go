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
