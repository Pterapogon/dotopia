package space

import "time"

const InviteLifetime = 24 * time.Hour

type Scope struct {
	Office int64 `json:"office"`
	Floor  int64 `json:"floor"`
	Room   int64 `json:"room"`
}

func (s Scope) Valid() bool {
	return s.Office > 0 && s.Floor >= 0 && s.Room >= 0 && (s.Room == 0 || s.Floor > 0)
}

func (r Role) CanInvite() bool { return r == Owner || r == Admin }
