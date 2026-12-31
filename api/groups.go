package main

import (
	"context"
	"errors"
	"net/http"
	"strconv"

	"dotopia/api/internal/dm"
	"dotopia/api/internal/group"
)

type groupStore interface {
	RemoveFile(context.Context, int64, int64, int64) ([]int64, error)
	ShareFile(context.Context, int64, int64, string, []byte) ([]int64, error)
	GroupFile(context.Context, int64, int64, int64) (string, []byte, error)
	CreateGroup(context.Context, int64, int64, string) (int64, error)
	ChangeGroup(context.Context, int64, int64, int64, bool) ([]int64, error)
	GroupInbox(context.Context, int64) ([]group.Thread, error)
	GroupHistory(context.Context, int64, int64, int64) (group.History, error)
	PostGroup(context.Context, int64, int64, string) ([]int64, error)
	ReadGroup(context.Context, int64, int64, int64) (bool, error)
}

func (m messages) groupEndpoints(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/groups/{group}/files", m.file)
	mux.HandleFunc("DELETE /api/groups/{group}/files/{seq}", m.file)
	mux.HandleFunc("GET /api/groups/{group}/files/{seq}", m.file)
	mux.HandleFunc("GET /api/groups", m.groupList)
	mux.HandleFunc("POST /api/groups", m.groupList)
	mux.HandleFunc("GET /api/groups/{group}", m.groupThread)
	mux.HandleFunc("POST /api/groups/{group}", m.groupThread)
	mux.HandleFunc("POST /api/groups/{group}/read", m.groupThread)
	mux.HandleFunc("POST /api/groups/{group}/members", m.groupThread)
}

func (m messages) groupList(w http.ResponseWriter, r *http.Request) {
	u, err := m.viewer(r)
	if err != nil {
		authFailure(w, err)
		return
	}
	if r.Method == http.MethodPost {
		var input struct {
			Office int64
			Name   string
		}
		if !readPost(w, r, &input) {
			return
		}
		id, err := m.groups.CreateGroup(r.Context(), u.ID, input.Office, input.Name)
		if err != nil {
			spaceFailure(w, err)
			return
		}
		m.updates.notify(u.ID)
		respond(w, 201, map[string]int64{"id": id})
		return
	}
	threads, err := m.groups.GroupInbox(r.Context(), u.ID)
	if err != nil {
		spaceFailure(w, err)
		return
	}
	respond(w, 200, threads)
}

func (m messages) groupThread(w http.ResponseWriter, r *http.Request) {
	u, err := m.viewer(r)
	if err != nil {
		authFailure(w, err)
		return
	}
	id, err := pathID(r, "group")
	if err != nil {
		spaceFailure(w, err)
		return
	}
	ctx := r.Context()
	var peers []int64
	switch r.Pattern {
	case "POST /api/groups/{group}/members":
		var input struct {
			Target int64
			Add    *bool
		}
		if !readPost(w, r, &input) {
			return
		}
		if input.Add == nil || input.Target <= 0 {
			w.WriteHeader(400)
			return
		}
		peers, err = m.groups.ChangeGroup(ctx, u.ID, id, input.Target, *input.Add)
	case "POST /api/groups/{group}/read":
		var input struct{ Through int64 }
		if !readPost(w, r, &input) {
			return
		}
		var changed bool
		changed, err = m.groups.ReadGroup(ctx, u.ID, id, input.Through)
		if changed {
			peers = []int64{u.ID}
		}
	case "POST /api/groups/{group}":
		var input struct{ Body string }
		if !readPost(w, r, &input) {
			return
		}
		peers, err = m.groups.PostGroup(ctx, u.ID, id, input.Body)
		if errors.Is(err, dm.ErrBody) {
			w.WriteHeader(400)
			return
		}
	default:
		var before int64
		if raw := r.URL.Query().Get("before"); raw != "" {
			before, err = strconv.ParseInt(raw, 10, 64)
			if err != nil || before < 1 {
				w.WriteHeader(400)
				return
			}
		}
		page, err := m.groups.GroupHistory(ctx, u.ID, id, before)
		if err != nil {
			spaceFailure(w, err)
			return
		}
		respond(w, 200, page)
		return
	}
	if err != nil {
		spaceFailure(w, err)
		return
	}
	m.updates.notify(peers...)
	w.WriteHeader(204)
}
