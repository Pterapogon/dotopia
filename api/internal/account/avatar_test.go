package account

import "testing"

func TestAvatarChange(t *testing.T) {
	for _, a := range []Avatar{{}, {Outfit: "other"}, {Outfit: "coat", Hat: "bow"}, {HairStyle: "short", HairColor: "dark"}, {HairStyle: "other"}, {HairColor: "red"}, {Pet: "unknown"}, {AvatarColor: "blue"}, {Pet: "none", AvatarColor: "grape"}} {
		if a.ValidChange() {
			t.Fatal(a)
		}
	}
	for _, a := range []Avatar{{Outfit: "shirt"}, {Outfit: "coat"}, {Outfit: "overalls"}, {AvatarKind: "catfolk"}, {AvatarKind: "dragon"}, {AvatarKind: "fox"}, {AvatarKind: "human"}, {HairStyle: "ponytail"}, {HairColor: "copper"}, {AvatarColor: "grape"}, {Pet: "cat"}, {Pet: "none"}} {
		if !a.ValidChange() {
			t.Fatal(a)
		}
	}
}
