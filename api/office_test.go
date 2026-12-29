package main

import (
	"context"
	"dotopia/api/internal/floor"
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
	return connectPath(t, server, "/api/office")
}
func connectPath(t *testing.T, server *httptest.Server, path string) *websocket.Conn {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	c, _, err := websocket.Dial(ctx, "ws"+strings.TrimPrefix(server.URL, "http")+path, &websocket.DialOptions{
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
	server := httptest.NewServer(testRoutes())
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
		testRoutes().ServeHTTP(w, r)
		if w.Code != 403 {
			t.Fatal(w.Code)
		}
	}
}

func testPlan() floor.Plan {
	return floor.Plan{Width: 22, Height: 12, Furniture: make([]int, 22*12)}
}

func TestPositionBroadcast(t *testing.T) {
	server := httptest.NewServer(testRoutes())
	defer server.Close()
	a := connect(t, server)
	first := receive(t, a)
	b := connect(t, server)
	second := receive(t, b)
	receive(t, a)
	if second.Players[0].Cell == second.Players[1].Cell {
		t.Fatal("overlapping spawn")
	}
	err := wsjson.Write(t.Context(), a, map[string]any{"direction": "ArrowRight", "id": second.Self, "x": 99, "y": 99})
	if err != nil {
		t.Fatal(err)
	}
	for _, conn := range []*websocket.Conn{a, b} {
		state := receive(t, conn)
		for _, p := range state.Players {
			if p.ID == first.Self && (p.X != 11 || p.Y != 7) {
				t.Fatal(p)
			}
			if p.ID == second.Self && (p.X != 10 || p.Y != 6) {
				t.Fatal(p)
			}
		}
	}
}

func TestBlockedAndRepeatedMove(t *testing.T) {
	plan := testPlan()
	plan.Furniture[7*22+11] = 1
	o := newOffice(plan)
	s := o.join()
	now := time.Now()
	o.move(s.player.ID, "ArrowRight", now)
	o.move(s.player.ID, "ArrowLeft", now.Add(time.Millisecond))
	if s.player.X != 10 {
		t.Fatal(s.player)
	}
	if o.move(s.player.ID, "teleport", now.Add(time.Second)) {
		t.Fatal("invalid input")
	}
	o.move(s.player.ID, "ArrowLeft", now.Add(2*time.Second))
	if s.player.X != 9 {
		t.Fatal(s.player)
	}
}

func testRoutes() http.Handler {
	return routes(testPlan(), func(*http.Request) (Identity, error) { return Identity{}, nil })
}
