package main

import (
	"crypto/rand"
	"testing"
	"time"
)

func privateOffice() *office {
	o := newOffice(testPlan())
	o.voice = issuer{rand.Text(), rand.Text() + rand.Text()}
	for range 5 {
		s := o.join()
		s.player.X, s.player.Y = 10, 7
	}
	return o
}

func TestPrivateOutsiderAtSamePosition(t *testing.T) {
	o := privateOffice()
	o.privateAction(1, privateCommand{Action: "invite", Targets: []int{2, 3}})
	id := o.state(2).Private.ID
	o.privateAction(4, privateCommand{Action: "accept", ID: id})
	if o.state(4).Private != nil || o.state(4).Grant != nil || o.state(1).Grant != nil {
		t.Fatal("uninvited join")
	}
	o.privateAction(2, privateCommand{Action: "accept", ID: id})
	o.optIn(1, true)
	o.optIn(3, true)
	o.optIn(4, true)
	o.optIn(5, true)
	a, b, c, d := o.state(1), o.state(2), o.state(3), o.state(4)
	if a.Grant == nil || b.Grant == nil || a.Grant.Room != b.Grant.Room || a.Listening || c.Grant != nil || c.Listening {
		t.Fatal("missing consent")
	}
	if d.Private != nil || d.Grant == nil || d.Grant.Room == a.Grant.Room || o.state(5).Grant.Room != d.Grant.Room {
		t.Fatal("private room exposed")
	}
	o.move(2, "ArrowDown", time.Now())
	o.move(2, "ArrowDown", time.Now().Add(time.Second))
	o.move(2, "ArrowDown", time.Now().Add(2*time.Second))
	if o.state(2).Grant.Room != a.Grant.Room {
		t.Fatal("movement changed private call")
	}
}

func TestPrivateRekeyAndDisconnect(t *testing.T) {
	o := privateOffice()
	o.privateAction(1, privateCommand{Action: "invite", Targets: []int{2, 3}})
	id := o.state(1).Private.ID
	o.privateAction(2, privateCommand{Action: "accept", ID: id})
	first := o.state(1).Grant.Room
	o.privateAction(3, privateCommand{Action: "accept", ID: id})
	second := o.state(1).Grant.Room
	o.leave(2)
	third := o.state(1).Grant.Room
	if first == second || second == third || first == third || o.state(3).Grant.Room != third {
		t.Fatal("room reuse")
	}
	o.leave(1)
	if s := o.state(3); s.Grant != nil || s.Private != nil || s.Listening {
		t.Fatal("unexpected fallback")
	}
}

func TestPrivateBusyAndDisabled(t *testing.T) {
	o := privateOffice()
	o.optIn(2, true)
	o.privateAction(1, privateCommand{Action: "invite", Targets: []int{2, 3}})
	if !o.state(1).PrivateFailed || o.state(3).Private != nil {
		t.Fatal("partial invitation")
	}
	o.voice = issuer{}
	o.privateAction(1, privateCommand{Action: "invite", Targets: []int{3}})
	if o.state(3).Private != nil {
		t.Fatal("voice disabled")
	}
}
