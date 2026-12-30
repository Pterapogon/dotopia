package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestInboxAudience(t *testing.T) {
	h := &inboxUpdates{}
	first, closeFirst := h.subscribe(1)
	second, closeSecond := h.subscribe(1)
	peer, closePeer := h.subscribe(2)
	other, closeOther := h.subscribe(3)
	<-first
	<-second
	<-peer
	<-other
	h.notify(1, 2)
	h.notify(1, 2)
	if len(first) != 1 || len(second) != 1 || len(peer) != 1 || len(other) != 0 {
		t.Fatal("wrong audience")
	}
	closeFirst()
	closeSecond()
	closePeer()
	closeOther()
	if len(h.tabs) != 0 {
		t.Fatal("leaked subscriptions")
	}
}

func TestInboxSocket(t *testing.T) {
	h := &inboxUpdates{}
	mux := http.NewServeMux()
	m := messages{updates: h, current: fixtureSpaces().current}
	m.endpoints(mux)
	r := httptest.NewRequest("GET", "/api/dm/socket", nil)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, r)
	if w.Code != 403 {
		t.Fatal("origin")
	}
	r.Header.Set("X-Dotopia-User", "2")
	if _, err := m.viewer(r); err == nil {
		t.Fatal("account switched")
	}
	server := httptest.NewServer(mux)
	defer server.Close()
	c := connectPath(t, server, "/api/dm/socket")
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	for i := 0; i < 2; i++ {
		_, data, err := c.Read(ctx)
		if err != nil || string(data) != "refresh" {
			t.Fatal("invalid signal")
		}
		h.notify(1)
	}
}
