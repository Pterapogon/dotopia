package main

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func playerFor(t *testing.T, o *office, viewer, subject int) participant {
	t.Helper()
	for _, p := range o.state(viewer).Players {
		if p.ID == subject {
			return p
		}
	}
	t.Fatal("missing participant")
	return participant{}
}
func TestOwnAvailability(t *testing.T) {
	o := newOffice(testPlan())
	o.joinAs(Identity{DisplayName: "星"})
	o.joinAs(Identity{DisplayName: "来客", Guest: true})
	for _, status := range []string{"away", "focus", "available"} {
		o.updatePresence(1, presenceUpdate{Availability: status})
		o.updatePresence(1, presenceUpdate{Availability: "onCall"})
		if p := playerFor(t, o, 2, 1); p.Availability != status || p.DisplayName != "星" || p.Guest {
			t.Fatal(p)
		}
		if p := playerFor(t, o, 1, 2); p.Availability != "available" || !p.Guest {
			t.Fatal(p)
		}
	}
}

func TestPrivatePresenceHidden(t *testing.T) {
	o := privateOffice()
	o.privateAction(1, privateCommand{Action: "invite", Targets: []int{2, 3}})
	o.privateAction(2, privateCommand{Action: "accept", ID: o.state(2).Private.ID})
	room := o.state(1).Grant.Room
	for _, id := range []int{1, 2, 4} {
		o.updatePresence(id, presenceUpdate{ConnectedRoom: &room})
	}
	if len(playerFor(t, o, 1, 2).TalkingWith) != 1 || o.members[4].connectedRoom != "" {
		t.Fatal("connection report")
	}
	for _, viewer := range []int{3, 4, 5} {
		if len(playerFor(t, o, viewer, 1).TalkingWith) != 0 {
			t.Fatal("private activity exposed")
		}
		if viewer != 3 {
			data, _ := json.Marshal(o.state(viewer))
			if strings.Contains(string(data), room) || strings.Contains(string(data), "talkingWith") {
				t.Fatal("private metadata exposed")
			}
		}
	}
}

func TestProximityPresence(t *testing.T) {
	o := privateOffice()
	o.refreshIdentity(5, Identity{Guest: true})
	o.optIn(1, true)
	o.optIn(2, true)
	room := o.state(1).Grant.Room
	o.updatePresence(1, presenceUpdate{ConnectedRoom: &room})
	if len(playerFor(t, o, 4, 1).TalkingWith) != 0 {
		t.Fatal("waiting")
	}
	o.updatePresence(2, presenceUpdate{ConnectedRoom: &room})
	if len(playerFor(t, o, 4, 1).TalkingWith) != 1 || len(playerFor(t, o, 5, 1).TalkingWith) != 0 {
		t.Fatal("audience")
	}
	o.optIn(2, false)
	if len(playerFor(t, o, 4, 1).TalkingWith) != 0 {
		t.Fatal("old connection")
	}
}

func TestHandOrder(t *testing.T) {
	o := newOffice(testPlan())
	o.join()
	o.joinAs(Identity{Guest: true})
	raise := func(id int, up bool) { o.updatePresence(id, presenceUpdate{Raise: &up}) }
	raise(2, true)
	raise(1, true)
	raise(2, true)
	if playerFor(t, o, 1, 2).Hand != 1 || playerFor(t, o, 2, 1).Hand != 2 {
		t.Fatal("unexpected hand order")
	}
	raise(2, false)
	if playerFor(t, o, 1, 2).Hand != 0 {
		t.Fatal("lower hand")
	}
	raise(2, true)
	if playerFor(t, o, 1, 2).Hand != 3 {
		t.Fatal("rejoin queue")
	}
	o.leave(2)
	if o.join().player.Hand != 0 {
		t.Fatal("hand survived disconnect")
	}
}

func TestAvatarColor(t *testing.T) {
	o := newOffice(testPlan())
	o.join()
	o.join()
	for _, color := range []string{"mint", "sky", "peach", "grape", "lemon"} {
		o.updatePresence(1, presenceUpdate{AvatarColor: color})
		o.updatePresence(1, presenceUpdate{AvatarColor: "unknown"})
		if playerFor(t, o, 2, 1).AvatarColor != color || playerFor(t, o, 1, 2).AvatarColor != "" {
			t.Fatal("invalid color or actor")
		}
	}
}

func TestPoseEndsOnMovement(t *testing.T) {
	o := newOffice(testPlan())
	o.join()
	o.join()
	for _, pose := range []string{"sit", "sleep", "dance"} {
		o.updatePresence(1, presenceUpdate{Pose: pose})
		o.updatePresence(1, presenceUpdate{Pose: "unknown"})
		if playerFor(t, o, 2, 1).Pose != pose || playerFor(t, o, 2, 2).Pose != "" {
			t.Fatal("unexpected pose")
		}
	}
	o.move(1, "ArrowDown", time.Now())
	if playerFor(t, o, 2, 1).Pose != "" {
		t.Fatal("still dancing")
	}
}

func TestPetFollowsOnlyItsOwner(t *testing.T) {
	o := newOffice(testPlan())
	o.join()
	o.join()
	for _, pet := range []string{"cat", "bunny"} {
		o.updatePresence(1, presenceUpdate{Pet: pet})
		o.updatePresence(1, presenceUpdate{Pet: "unknown"})
		o.move(1, "ArrowDown", time.Now())
		if playerFor(t, o, 2, 1).Pet != pet || playerFor(t, o, 1, 2).Pet != "" {
			t.Fatal("unexpected pet")
		}
	}
	o.updatePresence(1, presenceUpdate{Pet: "none"})
	if playerFor(t, o, 2, 1).Pet != "" {
		t.Fatal("pet still visible")
	}
}

func TestAvatarKindAndHat(t *testing.T) {
	o := newOffice(testPlan())
	o.join()
	o.join()
	for _, kind := range []string{"slime", "robot", "ghost", "human", "fox", "dragon", "catfolk"} {
		o.updatePresence(1, presenceUpdate{AvatarKind: kind})
		for _, hat := range []string{"crown", "sprout", "bow", "none"} {
			o.updatePresence(1, presenceUpdate{Hat: hat})
			o.updatePresence(1, presenceUpdate{AvatarKind: "unknown"})
			o.updatePresence(1, presenceUpdate{Hat: "invalid"})
			o.updatePresence(1, presenceUpdate{AvatarKind: "robot", Hat: "bow"})
			if hat == "none" {
				hat = ""
			}
			p := playerFor(t, o, 2, 1)
			if p.Hat != hat || p.AvatarKind != kind {
				t.Fatal("unexpected appearance")
			}
		}
	}
}

func TestOutfitVisibleToPeer(t *testing.T) {
	o := newOffice(testPlan())
	o.join()
	o.join()
	o.updatePresence(1, presenceUpdate{AvatarKind: "human"})
	for _, outfit := range []string{"coat", "overalls", "shirt"} {
		o.updatePresence(1, presenceUpdate{Outfit: outfit})
		o.updatePresence(1, presenceUpdate{Outfit: "other"})
		o.updatePresence(1, presenceUpdate{Outfit: "coat", AvatarKind: "ghost"})
		if p := playerFor(t, o, 2, 1); p.Outfit != outfit || p.AvatarKind != "human" {
			t.Fatal("outfit not synchronized")
		}
	}
}
