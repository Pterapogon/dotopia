package main

import "testing"

func TestBoardIsolationAndReplacement(t *testing.T) {
	o := privateOffice()
	o.privateAction(1, privateCommand{Action: "invite", Targets: []int{2, 3}})
	id := o.state(1).Private.ID
	o.privateAction(2, privateCommand{Action: "accept", ID: id})
	o.optIn(4, true)
	o.optIn(5, true)
	cmd := boardCommand{Room: o.state(1).Grant.Room, Action: "draw", Points: []int{4, 5}}
	for _, other := range []int{3, 4, 5} {
		if o.state(other).Board != nil {
			t.Fatal("board disclosed")
		}
		o.draw(other, cmd)
	}
	o.draw(1, cmd)
	if b := o.state(2).Board; b.Revision != 1 || b.Strokes[0].Author != 1 {
		t.Fatal("wrong writers")
	}
	o.privateAction(3, privateCommand{Action: "accept", ID: id})
	o.draw(1, cmd)
	for _, peer := range []int{1, 2, 3} {
		if len(o.state(peer).Board.Strokes) != 0 {
			t.Fatal("old board carried over")
		}
	}
	cmd.Room = o.state(2).Grant.Room
	o.draw(2, cmd)
	o.leave(3)
	if o.state(1).Board.Revision != 0 {
		t.Fatal("board survived departure")
	}
	o.leave(1)
	if o.state(2).Board != nil {
		t.Fatal("board survived call")
	}
}
