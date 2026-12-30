package conversation

import (
	"slices"
	"testing"
	"time"
)

func idle(id int) bool { return id <= 4 }

func TestExclusiveConsent(t *testing.T) {
	var r Registry
	now := time.Now()
	for _, ids := range [][]int{nil, {1}, {2, 2}, {0}, {2, 5}} {
		if r.Start(1, ids, idle, now) || r.ViewFor(1) != nil {
			t.Fatal("invalid target accepted")
		}
	}
	if !r.Start(1, []int{3, 2}, idle, now) {
		t.Fatal("start")
	}
	before := r.ViewFor(2)
	if r.Start(4, []int{2}, idle, now) || r.ViewFor(4) != nil || r.Accept(4, before.ID, now) {
		t.Fatal("outsider")
	}
	if !r.Accept(2, before.ID, now) || r.Accept(2, before.ID, now) {
		t.Fatal("consent")
	}
	if !slices.Equal(before.Pending, []int{3, 2}) || !slices.Equal(r.ViewFor(1).Joined, []int{1, 2}) {
		t.Fatal("snapshot")
	}
	if !r.Leave(1, before.ID) || r.ViewFor(2) != nil || r.ViewFor(3) != nil {
		t.Fatal("host left")
	}
	if !r.Start(1, []int{2}, idle, now) || r.Accept(2, before.ID, now) || r.Leave(2, before.ID) || r.Expire(1, before.ID, now.Add(InvitationTTL)) {
		t.Fatal("stale action")
	}
}

func TestTimeoutAndDecline(t *testing.T) {
	var r Registry
	now := time.Now()
	r.Start(1, []int{2, 3}, idle, now)
	id := r.ViewFor(1).ID
	end := now.Add(InvitationTTL)
	if !r.Accept(2, id, now) || r.Accept(3, id, end) || !r.Expire(1, id, end) || r.ViewFor(3) != nil || r.ViewFor(2) == nil {
		t.Fatal("expiry")
	}
	if !r.Leave(2, id) || r.ViewFor(1) != nil {
		t.Fatal("last peer")
	}
	r.Start(1, []int{2}, idle, now)
	if !r.Leave(2, r.ViewFor(2).ID) || r.ViewFor(1) != nil {
		t.Fatal("decline")
	}
	r.Start(1, []int{2}, idle, now)
	if !r.Expire(1, r.ViewFor(1).ID, end) || r.ViewFor(1) != nil {
		t.Fatal("no answer")
	}
}
