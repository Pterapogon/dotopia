package account

// Avatar stores account-wide choices. An empty color uses the default palette.
type Avatar struct {
	AvatarColor string `json:"avatarColor,omitempty"`
	Pet         string `json:"pet,omitempty"`
}

// A change affects one choice, so concurrent edits cannot reset the other.
func (a Avatar) ValidChange() bool {
	if a.Pet != "" {
		return a.AvatarColor == "" && (a.Pet == "none" || a.Pet == "cat" || a.Pet == "bunny")
	}
	switch a.AvatarColor {
	case "mint", "sky", "peach", "grape", "lemon":
		return true
	}
	return false
}
