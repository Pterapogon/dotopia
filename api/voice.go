package main

import (
	"crypto/rand"
	"dotopia/api/internal/board"
	"slices"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type issuer struct{ key, secret string }
type voiceGrant struct {
	Room  string `json:"room"`
	Token string `json:"token"`
}

func (i issuer) enabled() bool { return i.key != "" && len(i.secret) >= 32 }

func (i issuer) grant(room string, id int, private bool) *voiceGrant {
	sources := []string{"microphone"}
	if private {
		sources = append(sources, "camera", "screen_share")
	}
	now := time.Now()
	claims := jwt.MapClaims{
		"iss": i.key, "sub": strconv.Itoa(id), "nbf": now.Add(-5 * time.Second).Unix(), "exp": now.Add(90 * time.Second).Unix(),
		"video": map[string]any{"room": room, "roomJoin": true, "canSubscribe": true, "canPublish": true, "canPublishSources": sources, "canPublishData": false},
	}
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(i.secret))
	if err != nil {
		return nil
	}
	return &voiceGrant{Room: room, Token: token}
}

func (o *office) optIn(id int, on bool) {
	o.mu.Lock()
	defer o.mu.Unlock()
	s := o.members[id]
	if !o.voice.enabled() || s == nil || s.listening == on || o.calls.ViewFor(id) != nil {
		return
	}
	s.privateFailed = false
	s.listening = on
	o.notify()
}

// Recompute under the office lock. Each member must be in range of every
// other member. Stable ID order breaks ties between overlapping groups.
func (o *office) regroup() {
	if !o.voice.enabled() {
		return
	}
	var ids []int
	for id, s := range o.members {
		if v := o.calls.ViewFor(id); v != nil {
			if id == v.Host {
				o.assign(v.Joined, true)
			}
			if slices.Contains(v.Pending, id) {
				s.grant = nil
				s.group = nil
				s.board = nil
			}
		} else if s.listening {
			ids = append(ids, id)
		} else {
			s.group = nil
			s.board = nil
			s.grant = nil
		}
	}
	slices.Sort(ids)
	var groups [][]int
	for _, id := range ids {
		matched := false
		for j, group := range groups {
			if o.nearAll(id, group) {
				groups[j] = append(group, id)
				matched = true
				break
			}
		}
		if !matched {
			groups = append(groups, []int{id})
		}
	}
	for _, group := range groups {
		o.assign(group, false)
	}
}

func (o *office) assign(group []int, private bool) {
	first := o.members[group[0]]
	if slices.Equal(group, first.group) {
		return
	}
	// Never reuse a room after its membership changes.
	room := rand.Text()
	var shared *board.Board
	if private && len(group) > 1 {
		shared = &board.Board{Strokes: []board.Stroke{}}
	}
	for _, id := range group {
		s := o.members[id]
		s.group = group
		s.board = shared
		s.grant = nil
		if len(group) > 1 {
			s.grant = o.voice.grant(room, id, private)
		}
	}
}

func (o *office) nearAll(id int, group []int) bool {
	a := o.members[id].player
	for _, peer := range group {
		b := o.members[peer].player
		dx, dy := a.X-b.X, a.Y-b.Y
		if dx*dx+dy*dy > 4 {
			return false
		}
	}
	return true
}
