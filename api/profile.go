package main

import (
	"net/http"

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
