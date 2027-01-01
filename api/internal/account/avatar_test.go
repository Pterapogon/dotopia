package account

import "testing"

func TestAvatarChange(t *testing.T) {
	for _, a := range []Avatar{{}, {HairStyle: "short", HairColor: "dark"}, {HairStyle: "other"}, {HairColor: "red"}, {Pet: "unknown"}, {AvatarColor: "blue"}, {Pet: "none", AvatarColor: "grape"}} {
		if a.ValidChange() {
			t.Fatal(a)
		}
	}
	for _, a := range []Avatar{{AvatarKind: "human"}, {HairStyle: "ponytail"}, {HairColor: "copper"}, {AvatarColor: "grape"}, {Pet: "cat"}, {Pet: "none"}} {
		if !a.ValidChange() {
			t.Fatal(a)
		}
	}
}
