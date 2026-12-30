// Package conversation manages private calls within a single office room.
// IDs belong to live connections, never to reusable account or avatar names.
package conversation

import (
	"slices"
	"time"
)

const InvitationTTL = 30 * time.Second

type View struct {
	ID      int   `json:"id"`
	Host    int   `json:"host"`
	Joined  []int `json:"joined"`
	Pending []int `json:"pending"`
}

type call struct {
	View
	deadline time.Time
}

// Registry is owned by the room and accessed under its lock.
type Registry struct {
	next     int
	byPlayer map[int]*call
}

func (r *Registry) Start(host int, targets []int, idle func(int) bool, now time.Time) bool {
	if len(targets) == 0 {
		return false
	}
	seen := map[int]bool{}
	for _, id := range append([]int{host}, targets...) {
		if id <= 0 || seen[id] || r.byPlayer[id] != nil || !idle(id) {
			return false
		}
		seen[id] = true
	}
	if r.byPlayer == nil {
		r.byPlayer = make(map[int]*call)
	}
	r.next++
	c := &call{View: View{ID: r.next, Host: host, Joined: []int{host}, Pending: slices.Clone(targets)}, deadline: now.Add(InvitationTTL)}
	for id := range seen {
		r.byPlayer[id] = c
	}
	return true
}

func (r *Registry) ViewFor(id int) *View {
	c := r.byPlayer[id]
	if c == nil {
		return nil
	}
	// Snapshots can still be encoded after the room lock is released.
	v := c.View
	v.Joined = slices.Clone(v.Joined)
	v.Pending = slices.Clone(v.Pending)
	return &v
}

func (r *Registry) Accept(id, callID int, now time.Time) bool {
	c := r.byPlayer[id]
	if c == nil || c.ID != callID || !now.Before(c.deadline) {
		return false
	}
	i := slices.Index(c.Pending, id)
	if i < 0 {
		return false
	}
	c.Pending = slices.Delete(c.Pending, i, i+1)
	c.Joined = append(c.Joined, id)
	slices.Sort(c.Joined)
	return true
}

func (r *Registry) Leave(id, callID int) bool {
	c := r.byPlayer[id]
	if c == nil || c.ID != callID {
		return false
	}
	delete(r.byPlayer, id)
	c.Pending = slices.DeleteFunc(c.Pending, func(i int) bool { return i == id })
	c.Joined = slices.DeleteFunc(c.Joined, func(i int) bool { return i == id })
	if id == c.Host || len(c.Joined)+len(c.Pending) == 1 {
		for _, peer := range c.Joined {
			delete(r.byPlayer, peer)
		}
		for _, peer := range c.Pending {
			delete(r.byPlayer, peer)
		}
	}
	return true
}

// Expire only unanswered invitations. Accepted callers can keep talking.
func (r *Registry) Expire(host, callID int, now time.Time) bool {
	c := r.byPlayer[host]
	if c == nil || c.Host != host || c.ID != callID || now.Before(c.deadline) || len(c.Pending) == 0 {
		return false
	}
	for _, id := range c.Pending {
		delete(r.byPlayer, id)
	}
	c.Pending = []int{}
	if len(c.Joined) == 1 {
		delete(r.byPlayer, host)
	}
	return true
}
