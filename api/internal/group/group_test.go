package group

import "testing"

func TestMembership(t *testing.T) {
	m := Members{{ID: 4}, {ID: 2}}
	if !m.CanChange(4, 6, true) || !m.CanChange(4, 2, false) || !m.CanChange(2, 2, false) {
		t.Fatal("allowed changes")
	}
	if m.CanChange(2, 6, true) || m.CanChange(4, 2, true) || m.CanChange(2, 4, false) || m.CanChange(6, 4, false) {
		t.Fatal("unauthorized change")
	}
	if !m[1:].CanChange(2, 6, true) {
		t.Fatal("succession")
	}
}
