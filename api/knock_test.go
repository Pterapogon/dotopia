package main

import (
	"testing"
	"time"
)

func TestKnockAudience(t *testing.T) {
	o := privateOffice()
	now := time.Now()
	o.knock(1, knockCommand{Action: "send", Target: 2}, now)
	first := o.state(2).Knocks[0]
	if first.From != 1 || len(o.state(3).Knocks) != 0 || o.state(3).Receipt != nil || o.state(1).Receipt.Status != "sent" {
		t.Fatal("recipients")
	}
	o.knock(3, knockCommand{Action: "confirm", ID: first.ID}, now)
	o.knock(1, knockCommand{Action: "send", Target: 3}, now)
	if len(o.state(2).Knocks) != 1 || len(o.state(3).Knocks) != 0 || o.state(1).Receipt.Status != "sent" {
		t.Fatal("forgery or cooldown")
	}
	o.knock(1, knockCommand{Action: "send", Target: 3}, now.Add(knockInterval))
	o.knock(2, knockCommand{Action: "confirm", ID: first.ID}, now.Add(2*knockInterval))
	if len(o.state(2).Knocks) != 0 || len(o.state(1).Knocks) != 1 || !o.state(1).Knocks[0].Confirmed || o.state(2).Grant != nil {
		t.Fatal("confirmation")
	}
}

func TestKnockBoundaries(t *testing.T) {
	o := privateOffice()
	now := time.Now()
	for i, target := range []int{1, 99, 2} {
		o.knock(1, knockCommand{Action: "send", Target: target}, now.Add(time.Duration(i)*knockInterval))
		if target != 2 && o.state(1).Receipt.Status != "unavailable" {
			t.Fatal("target")
		}
	}
	first := o.state(2).Knocks[0]
	o.expireKnock(2, first.ID)
	if len(o.state(2).Knocks) != 0 {
		t.Fatal("expiry")
	}
	o.knock(3, knockCommand{Action: "send", Target: 2}, now)
	o.knock(2, knockCommand{Action: "dismiss", ID: o.state(2).Knocks[0].ID}, now)
	if len(o.state(3).Knocks) != 0 || len(o.state(2).Knocks) != 0 {
		t.Fatal("dismiss")
	}
	o.knock(4, knockCommand{Action: "send", Target: 2}, now)
	o.leave(4)
	if len(o.state(2).Knocks) != 0 {
		t.Fatal("sender left")
	}
}
