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

type Request struct {
	ID     int64  `json:"id"`
	Name   string `json:"name"`
	Office string `json:"office"`
	Floor  string `json:"floor"`
	Room   string `json:"room"`
}

type Visit struct {
	DisplayName string `json:"-"`
	Status      string `json:"status"`
	Rooms       []Room `json:"rooms"`
}

func (v Visit) Allows(room int64) bool {
	if v.Status != "approved" {
		return false
	}
	for _, candidate := range v.Rooms {
		if candidate.ID == room {
			return true
		}
	}
	return false
}
