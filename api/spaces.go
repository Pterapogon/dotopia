package main

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"strconv"
	"sync"

	"dotopia/api/internal/account"
	"dotopia/api/internal/floor"
	"dotopia/api/internal/space"
)

func pathID(r *http.Request, name string) (int64, error) {
	id, err := strconv.ParseInt(r.PathValue(name), 10, 64)
	if err != nil || id < 1 {
		return 0, space.ErrDenied
	}
	return id, nil
}

type catalog interface {
	SaveAvatar(context.Context, int64, account.Avatar) error
	SaveDisplayName(context.Context, int64, string) error
	Visit(context.Context, string, int64) (space.Visit, error)
	Apply(context.Context, string, string, string) error
	Pending(context.Context, int64) ([]space.Request, error)
	Decide(context.Context, int64, int64, bool) error
	Invite(context.Context, int64, space.Scope, string) error
	Admins(context.Context, int64, int64) ([]int64, error)
	SetAdmin(context.Context, int64, int64, int64, bool) error
	Offices(context.Context, int64) ([]space.Office, error)
	CreateSpace(context.Context, int64, int64, int64, string) (int64, error)
	CanEnter(context.Context, int64, int64) error
}

type spaces struct {
	updates *inboxUpdates
	current func(*http.Request) (account.User, error)
	store   catalog
}

func (s spaces) verify(r *http.Request) (Identity, error) {
	if r.Pattern == guestSocket {
		room, err := pathID(r, "room")
		if err != nil {
			return Identity{}, err
		}
		v, err := s.store.Visit(r.Context(), guestOf(r), room)
		if err != nil {
			return Identity{}, err
		}
		if !v.Allows(room) {
			return Identity{}, space.ErrDenied
		}
		return Identity{DisplayName: v.DisplayName, Guest: true}, nil
	}
	u, err := s.current(r)
	if err != nil {
		return Identity{}, err
	}
	if r.PathValue("room") != "" {
		room, err := pathID(r, "room")
		if err != nil {
			return Identity{}, err
		}
		if err := s.store.CanEnter(r.Context(), u.ID, room); err != nil {
			return Identity{}, err
		}
	}
	return Identity{DisplayName: u.DisplayName, Avatar: u.Avatar}, nil
}

func spaceFailure(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, space.ErrName):
		w.WriteHeader(400)
	case errors.Is(err, space.ErrDenied):
		w.WriteHeader(404)
	case errors.Is(err, space.ErrConflict):
		w.WriteHeader(409)
	default:
		authFailure(w, err)
	}
}

func (s spaces) endpoints(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/profile", s.profile)
	mux.HandleFunc("POST /api/profile/avatar", s.avatar)
	mux.HandleFunc("POST /api/invitations", s.invite)
	mux.HandleFunc("POST /api/guest/apply", s.apply)
	mux.HandleFunc("GET /api/guest/visit", s.visit)
	mux.HandleFunc("GET /api/invitations/pending", s.pending)
	mux.HandleFunc("POST /api/invitations/{id}/decision", s.decide)
	mux.HandleFunc("GET /api/offices/{office}/admins", s.admins)
	mux.HandleFunc("PUT /api/offices/{office}/admins/{target}", s.admins)
	mux.HandleFunc("DELETE /api/offices/{office}/admins/{target}", s.admins)
	mux.HandleFunc("GET /api/offices", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		user, err := s.current(r)
		if err != nil {
			authFailure(w, err)
			return
		}
		list, err := s.store.Offices(r.Context(), user.ID)
		if err != nil {
			spaceFailure(w, err)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(list)
	})
	mux.HandleFunc("POST /api/offices", s.create)
	mux.HandleFunc("POST /api/offices/{office}/floors", s.create)
	mux.HandleFunc("POST /api/offices/{office}/floors/{floor}/rooms", s.create)
}

func (s spaces) create(w http.ResponseWriter, r *http.Request) {
	if r.Header.Get("Origin") != origin {
		w.WriteHeader(403)
		return
	}
	u, err := s.current(r)
	if err != nil {
		authFailure(w, err)
		return
	}
	var officeID, floorID int64
	if r.PathValue("office") != "" {
		officeID, err = pathID(r, "office")
		if err != nil {
			spaceFailure(w, err)
			return
		}
	}
	if r.PathValue("floor") != "" {
		floorID, err = pathID(r, "floor")
		if err != nil {
			spaceFailure(w, err)
			return
		}
	}
	if media, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type")); media != "application/json" {
		w.WriteHeader(415)
		return
	}
	var input struct{ Name string }
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096))
	d.DisallowUnknownFields()
	if d.Decode(&input) != nil || d.Decode(new(any)) != io.EOF {
		w.WriteHeader(400)
		return
	}
	id, err := s.store.CreateSpace(r.Context(), u.ID, officeID, floorID, input.Name)
	if err != nil {
		spaceFailure(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(201)
	json.NewEncoder(w).Encode(map[string]int64{"id": id})
}

type activeRoom struct {
	*office
	refs int
}

// A room stays alive while any request holds a reference, including upgrades.
func roomHandler(plan floor.Plan, verify verifyPlayer, voice issuer) http.HandlerFunc {
	var mu sync.Mutex
	rooms := map[int64]*activeRoom{}
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := pathID(r, "room")
		if err != nil {
			spaceFailure(w, err)
			return
		}
		mu.Lock()
		room := rooms[id]
		if room == nil {
			room = &activeRoom{office: newOffice(plan)}
			room.verify = verify
			room.voice = voice
			rooms[id] = room
		}
		room.refs++
		mu.Unlock()
		defer func() {
			mu.Lock()
			defer mu.Unlock()
			room.refs--
			if room.refs == 0 {
				delete(rooms, id)
			}
		}()
		room.ServeHTTP(w, r)
	}
}

func (s spaces) admins(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	write := r.Method == http.MethodPut || r.Method == http.MethodDelete
	if write && r.Header.Get("Origin") != origin {
		w.WriteHeader(http.StatusForbidden)
		return
	}
	user, err := s.current(r)
	if err != nil {
		authFailure(w, err)
		return
	}
	office, err := pathID(r, "office")
	if err != nil {
		spaceFailure(w, err)
		return
	}
	if write {
		target, err := pathID(r, "target")
		if err != nil {
			spaceFailure(w, err)
			return
		}
		if err := s.store.SetAdmin(r.Context(), user.ID, office, target, r.Method == http.MethodPut); err != nil {
			spaceFailure(w, err)
			return
		}
		s.updates.notify(user.ID, target)
		w.WriteHeader(http.StatusNoContent)
		return
	}
	ids, err := s.store.Admins(r.Context(), user.ID, office)
	if err != nil {
		spaceFailure(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(ids)
}
