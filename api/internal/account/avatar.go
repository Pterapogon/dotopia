package account

import "slices"

// Avatar stores account-wide choices. An empty color uses the default palette.
type Avatar struct {
	Outfit      string `json:"outfit,omitempty"`
	HairStyle   string `json:"hairStyle,omitempty"`
	HairColor   string `json:"hairColor,omitempty"`
	AvatarKind  string `json:"avatarKind,omitempty"`
	Hat         string `json:"hat,omitempty"`
	AvatarColor string `json:"avatarColor,omitempty"`
	Pet         string `json:"pet,omitempty"`
}

// A change affects one choice, so concurrent edits cannot reset the other.
func (a Avatar) ValidChange() bool {
	count := 0
	for _, field := range []struct {
		value   string
		options []string
	}{
		{a.AvatarKind, []string{"slime", "robot", "ghost", "human", "fox", "dragon", "catfolk"}},
		{a.Hat, []string{"none", "crown", "sprout", "bow"}},
		{a.Pet, []string{"none", "cat", "bunny"}},
		{a.AvatarColor, []string{"mint", "sky", "peach", "grape", "lemon"}},
		{a.Outfit, []string{"shirt", "coat", "overalls"}},
		{a.HairStyle, []string{"short", "bob", "ponytail"}},
		{a.HairColor, []string{"dark", "copper", "silver"}},
	} {
		if field.value == "" {
			continue
		}
		if !slices.Contains(field.options, field.value) {
			return false
		}
		count++
	}
	return count == 1
}
