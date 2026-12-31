package main

import (
	"context"
	"net/http"
	"sync"
	"time"

	"github.com/coder/websocket"
)

// Each tab has its own buffered signal. The database remains authoritative.
type inboxUpdates struct {
	mu   sync.Mutex
	tabs map[int64]map[chan struct{}]bool
}

func (h *inboxUpdates) subscribe(user int64) (<-chan struct{}, func()) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.tabs == nil {
		h.tabs = make(map[int64]map[chan struct{}]bool)
	}
	if h.tabs[user] == nil {
		h.tabs[user] = make(map[chan struct{}]bool)
	}
	ch := make(chan struct{}, 1)
	h.tabs[user][ch] = true
	ch <- struct{}{} // Reconcile after initial connect or reconnect.
	return ch, func() {
		h.mu.Lock()
		defer h.mu.Unlock()
		delete(h.tabs[user], ch)
		if len(h.tabs[user]) == 0 {
			delete(h.tabs, user)
		}
	}
}

func (h *inboxUpdates) notify(users ...int64) {
	if h == nil {
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	for _, user := range users {
		for ch := range h.tabs[user] {
			select {
			case ch <- struct{}{}:
			default:
			}
		}
	}
}

func (m messages) socket(w http.ResponseWriter, r *http.Request) {
	if r.Header.Get("Origin") != origin {
		w.WriteHeader(403)
		return
	}
	u, err := m.current(r)
	if err != nil {
		authFailure(w, err)
		return
	}
	c, err := websocket.Accept(w, r, nil)
	if err != nil {
		return
	}
	defer c.CloseNow()
	ctx := c.CloseRead(r.Context())
	changes, stop := m.updates.subscribe(u.ID)
	defer stop()
	heartbeat := time.NewTicker(20 * time.Second)
	defer heartbeat.Stop()
	for {
		ping := false
		select {
		case <-ctx.Done():
			return
		case <-heartbeat.C:
			ping = true
		case <-changes:
		}
		current, err := m.current(r)
		if err != nil || current.ID != u.ID {
			return
		}
		write, cancel := context.WithTimeout(ctx, 5*time.Second)
		if ping {
			err = c.Ping(write)
		} else {
			err = c.Write(write, websocket.MessageText, []byte("refresh"))
		}
		cancel()
		if err != nil {
			return
		}
	}
}
