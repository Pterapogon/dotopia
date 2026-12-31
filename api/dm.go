package main

import (
	"context"
	"errors"
	"net/http"
	"strconv"

	"dotopia/api/internal/account"
	"dotopia/api/internal/dm"
	"dotopia/api/internal/space"
)

type messageStore interface {
	Inbox(context.Context, int64) ([]dm.Thread, error)
	History(context.Context, dm.Pair, int64) (dm.Page, error)
	SendDM(context.Context, dm.Pair, string) error
	ReadDM(context.Context, dm.Pair, int64) (bool, error)
}

type messages struct {
	groups  groupStore
	updates *inboxUpdates
	store   messageStore
	current func(*http.Request) (account.User, error)
}

func (m messages) endpoints(mux *http.ServeMux) {
	if m.groups != nil {
		m.groupEndpoints(mux)
	}
	if m.updates != nil {
		mux.HandleFunc("GET /api/dm/socket", m.socket)
	}
	mux.HandleFunc("GET /api/dm", m.inbox)
	mux.HandleFunc("GET /api/dm/{office}/{peer}", m.thread)
	mux.HandleFunc("POST /api/dm/{office}/{peer}", m.thread)
	mux.HandleFunc("POST /api/dm/{office}/{peer}/read", m.thread)
}

func (m messages) inbox(w http.ResponseWriter, r *http.Request) {
	u, err := m.viewer(r)
	if err != nil {
		authFailure(w, err)
		return
	}
	threads, err := m.store.Inbox(r.Context(), u.ID)
	if err != nil {
		spaceFailure(w, err)
		return
	}
	respond(w, 200, threads)
}

func (m messages) thread(w http.ResponseWriter, r *http.Request) {
	u, err := m.viewer(r)
	if err != nil {
		authFailure(w, err)
		return
	}
	office, e1 := pathID(r, "office")
	peer, e2 := pathID(r, "peer")
	p := dm.Pair{Office: office, Self: u.ID, Peer: peer}
	if e1 != nil || e2 != nil || !p.Valid() {
		spaceFailure(w, space.ErrDenied)
		return
	}
	ctx := r.Context()
	switch r.Pattern {
	case "POST /api/dm/{office}/{peer}":
		var input struct{ Body string }
		if !readPost(w, r, &input) {
			return
		}
		err = m.store.SendDM(ctx, p, input.Body)
		if errors.Is(err, dm.ErrBody) {
			w.WriteHeader(400)
			return
		}
		if err != nil {
			spaceFailure(w, err)
			return
		}
		m.updates.notify(p.Self, p.Peer)
		w.WriteHeader(201)
	case "POST /api/dm/{office}/{peer}/read":
		var input struct{ Through int64 }
		if !readPost(w, r, &input) {
			return
		}
		if input.Through <= 0 {
			w.WriteHeader(400)
			return
		}
		changed, err := m.store.ReadDM(ctx, p, input.Through)
		if err != nil {
			spaceFailure(w, err)
			return
		}
		if changed {
			m.updates.notify(p.Self)
		}
		w.WriteHeader(204)
	default:
		var before int64
		if raw := r.URL.Query().Get("before"); raw != "" {
			before, err = strconv.ParseInt(raw, 10, 64)
			if err != nil || before <= 0 {
				w.WriteHeader(400)
				return
			}
		}
		page, err := m.store.History(ctx, p, before)
		if err != nil {
			spaceFailure(w, err)
			return
		}
		respond(w, 200, page)
	}
}

// An old tab must not post under a different account after a cookie change.
func (m messages) viewer(r *http.Request) (account.User, error) {
	u, err := m.current(r)
	if expected := r.Header.Get("X-Dotopia-User"); err == nil && expected != "" && expected != strconv.FormatInt(u.ID, 10) {
		return account.User{}, account.ErrDenied
	}
	return u, err
}
