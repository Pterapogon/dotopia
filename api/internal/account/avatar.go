package account

// Avatar stores account-wide choices. An empty color uses the default palette.
type Avatar struct {
	AvatarKind  string `json:"avatarKind,omitempty"`
	Hat         string `json:"hat,omitempty"`
	AvatarColor string `json:"avatarColor,omitempty"`
	Pet         string `json:"pet,omitempty"`
}

// A change affects one choice, so concurrent edits cannot reset the other.
func (a Avatar) ValidChange() bool {
	if a.AvatarKind != "" {
		return a.Hat == "" && a.Pet == "" && a.AvatarColor == "" && (a.AvatarKind == "slime" || a.AvatarKind == "robot" || a.AvatarKind == "ghost")
	}
	if a.Hat != "" {
		return a.Pet == "" && a.AvatarColor == "" && (a.Hat == "none" || a.Hat == "crown" || a.Hat == "sprout" || a.Hat == "bow")
	}
	if a.Pet != "" {
		return a.AvatarColor == "" && (a.Pet == "none" || a.Pet == "cat" || a.Pet == "bunny")
	}
	switch a.AvatarColor {
	case "mint", "sky", "peach", "grape", "lemon":
		return true
	}
	return false
}
