package board

import "testing"

func TestOwnUndoAndSnapshot(t *testing.T) {
	var b Board
	p := []int{0, 0, 960, 540}
	if !b.Apply(1, "draw", 3, p) || !b.Apply(2, "draw", 0, p) {
		t.Fatal("draw")
	}
	old := b
	p[0] = 100
	if b.Apply(3, "undo", 0, nil) || !b.Apply(1, "undo", 0, nil) || b.Apply(1, "undo", 0, nil) {
		t.Fatal("undo scope")
	}
	if len(b.Strokes) != 1 || b.Strokes[0].Author != 2 || b.Revision != 3 || old.Strokes[0].Author != 1 || old.Strokes[0].Points[0] != 0 {
		t.Fatal("snapshot mutated")
	}
}
func TestLimits(t *testing.T) {
	var b Board
	for _, p := range [][]int{nil, {1}, {0, 0, 1}, {-1, 0}, {961, 0}, {0, 541}, make([]int, 2*MaxPoints+2)} {
		if b.Apply(1, "draw", 0, p) {
			t.Fatal("bad coordinates")
		}
	}
	p := []int{1, 2}
	if b.Apply(1, "clear", 0, p) || b.Apply(1, "draw", -1, p) || b.Apply(1, "draw", 4, p) {
		t.Fatal("bad operation")
	}
	for range MaxStrokes {
		if !b.Apply(1, "draw", 1, p) {
			t.Fatal("early limit")
		}
	}
	if b.Apply(1, "draw", 1, p) || !b.Apply(1, "undo", 0, nil) || !b.Apply(1, "draw", 1, p) {
		t.Fatal("capacity")
	}
}
