package main

import (
	"dotopia/api/internal/account"
	"net/http"
	"strconv"

	"dotopia/api/internal/space"
)

func (s spaces) profile(w http.ResponseWriter, r *http.Request) {
	var input struct {
		DisplayName *string `json:"displayName"`
	}
	if !readPost(w, r, &input) {
		return
	}
	u, err := s.current(r)
	if err != nil {
		authFailure(w, err)
		return
	}
	if input.DisplayName == nil {
		w.WriteHeader(400)
		return
	}
	name := *input.DisplayName
	if name != "" {
		name, err = space.Name(name)
		if err != nil {
			spaceFailure(w, err)
			return
		}
	}
	if err = s.store.SaveDisplayName(r.Context(), u.ID, name); err != nil {
		spaceFailure(w, err)
		return
	}
	respond(w, 200, map[string]string{"displayName": name})
}

func (s spaces) avatar(w http.ResponseWriter, r *http.Request) {
	var change account.Avatar
	if !readPost(w, r, &change) {
		return
	}
	u, err := s.current(r)
	if err != nil {
		authFailure(w, err)
		return
	}
	// A different account may have signed in from another tab.
	if r.Header.Get("X-Dotopia-User") != strconv.FormatInt(u.ID, 10) {
		w.WriteHeader(403)
		return
	}
	if !change.ValidChange() {
		w.WriteHeader(400)
		return
	}
	if err := s.store.SaveAvatar(r.Context(), u.ID, change); err != nil {
		authFailure(w, err)
		return
	}
	w.WriteHeader(204)
}
