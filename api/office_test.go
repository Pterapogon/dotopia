package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
)

func connect(t *testing.T, server *httptest.Server) *websocket.Conn {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	c, _, err := websocket.Dial(ctx, "ws"+strings.TrimPrefix(server.URL, "http")+"/api/office", &websocket.DialOptions{
		HTTPHeader: http.Header{"Origin": {"https://dotopia.jp"}, "Host": {"dotopia.jp"}},
		Host:       "dotopia.jp",
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { c.CloseNow() })
	return c
}

func receive(t *testing.T, c *websocket.Conn) snapshot {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	var state snapshot
	if err := wsjson.Read(ctx, c, &state); err != nil {
		t.Fatal(err)
	}
	return state
}

func TestPresence(t *testing.T) {
	server := httptest.NewServer(routes())
	defer server.Close()
	a := connect(t, server)
	initial := receive(t, a)
	b := connect(t, server)
	second := receive(t, b)
	both := receive(t, a)
	if initial.Self == second.Self || both.Self != initial.Self || len(both.Players) != 2 || len(second.Players) != 2 {
		t.Fatal(initial, both, second)
	}
	b.CloseNow()
	alone := receive(t, a)
	if len(alone.Players) != 1 || alone.Players[0].ID != initial.Self {
		t.Fatal(alone)
	}
}

func TestOrigin(t *testing.T) {
	for _, origin := range []string{"", "https://example.org"} {
		r := httptest.NewRequest("GET", "https://dotopia.jp/api/office", nil)
		r.Header.Set("Origin", origin)
		w := httptest.NewRecorder()
		routes().ServeHTTP(w, r)
		if w.Code != 403 {
			t.Fatal(w.Code)
		}
	}
}
