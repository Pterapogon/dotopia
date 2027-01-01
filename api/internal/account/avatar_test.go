package account

import "testing"

func TestAvatarChange(t *testing.T) {
	for _, a := range []Avatar{{}, {Pet: "unknown"}, {AvatarColor: "blue"}, {Pet: "none", AvatarColor: "grape"}} {
		if a.ValidChange() {
			t.Fatal(a)
		}
	}
	for _, a := range []Avatar{{AvatarColor: "grape"}, {Pet: "cat"}, {Pet: "none"}} {
		if !a.ValidChange() {
			t.Fatal(a)
		}
	}
}
