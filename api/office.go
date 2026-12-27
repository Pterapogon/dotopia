package main

import (
	"context"
	"net/http"
	"sync"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
)

type participant struct {
	ID int `json:"id"`
}

type session struct {
	player  participant
	changed chan struct{}
}

type office struct {
	mu      sync.Mutex
	nextID  int
	members map[int]*session
}

func newOffice() *office {
	return &office{members: make(map[int]*session)}
}

// Call under mu. A slow client needs only the latest snapshot.
func (o *office) notify() {
	for _, s := range o.members {
		select {
		case s.changed <- struct{}{}:
		default:
		}
	}
}

func (o *office) join() *session {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.nextID++
	s := &session{player: participant{ID: o.nextID}, changed: make(chan struct{}, 1)}
	o.members[o.nextID] = s
	o.notify()
	return s
}

func (o *office) leave(id int) {
	o.mu.Lock()
	defer o.mu.Unlock()
	delete(o.members, id)
	o.notify()
}

type snapshot struct {
	Self    int           `json:"self"`
	Players []participant `json:"players"`
}

func (o *office) state(id int) snapshot {
	o.mu.Lock()
	defer o.mu.Unlock()
	state := snapshot{Self: id}
	for _, s := range o.members {
		state.Players = append(state.Players, s.player)
	}
	return state
}

func (o *office) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Header.Get("Origin") != "https://dotopia.jp" {
		http.Error(w, "invalid origin", http.StatusForbidden)
		return
	}
	conn, err := websocket.Accept(w, r, nil)
	if err != nil {
		return
	}
	defer conn.CloseNow()
	conn.SetReadLimit(256)
	s := o.join()
	id := s.player.ID
	defer o.leave(id)
	ctx := conn.CloseRead(r.Context())
	heartbeat := time.NewTicker(20 * time.Second)
	defer heartbeat.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-s.changed:
			write, cancel := context.WithTimeout(ctx, 5*time.Second)
			err = wsjson.Write(write, conn, o.state(id))
			cancel()
		case <-heartbeat.C:
			ping, cancel := context.WithTimeout(ctx, 5*time.Second)
			err = conn.Ping(ping)
			cancel()
		}
		if err != nil {
			return
		}
	}
}
