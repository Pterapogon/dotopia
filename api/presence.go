package main

import (
	"dotopia/api/internal/account"
	"net/http"
	"time"
)

// Identity contains only fields safe to share with peers in the same room.
type Identity struct {
	account.Avatar
	DisplayName string `json:"displayName,omitempty"`
	Guest       bool   `json:"guest,omitempty"`
}
type verifyPlayer func(*http.Request) (Identity, error)

type presenceUpdate struct {
	Outfit        string  `json:"outfit"`
	HairStyle     string  `json:"hairStyle"`
	HairColor     string  `json:"hairColor"`
	AvatarKind    string  `json:"avatarKind"`
	Hat           string  `json:"hat"`
	Pet           string  `json:"pet"`
	Pose          string  `json:"pose"`
	AvatarColor   string  `json:"avatarColor"`
	Raise         *bool   `json:"raise"`
	Reaction      string  `json:"reaction"`
	Availability  string  `json:"availability"`
	ConnectedRoom *string `json:"connectedRoom"`
}

func (o *office) refreshIdentity(id int, identity Identity) {
	o.mu.Lock()
	defer o.mu.Unlock()
	s := o.members[id]
	if s == nil {
		return
	}
	if identity.Guest && s.player.Guest {
		identity.Avatar = s.player.Avatar
	}
	if s.player.Identity != identity {
		s.player.Identity = identity
		o.notify()
	}
}

func (o *office) updatePresence(id int, p presenceUpdate) {
	o.mu.Lock()
	defer o.mu.Unlock()
	s := o.members[id]
	if s == nil {
		return
	}
	change := account.Avatar{Outfit: p.Outfit, HairStyle: p.HairStyle, HairColor: p.HairColor, AvatarKind: p.AvatarKind, Hat: p.Hat, Pet: p.Pet, AvatarColor: p.AvatarColor}
	if change != (account.Avatar{}) {
		if !change.ValidChange() {
			return
		}
	}
	if p.Outfit != "" {
		if s.player.Outfit != p.Outfit {
			s.player.Outfit = p.Outfit
			o.notify()
		}
		return
	}
	if p.HairStyle != "" || p.HairColor != "" {
		if p.HairStyle != "" {
			s.player.HairStyle = p.HairStyle
		} else {
			s.player.HairColor = p.HairColor
		}
		o.notify()
		return
	}
	if p.AvatarKind != "" {
		if s.player.AvatarKind != p.AvatarKind {
			s.player.AvatarKind = p.AvatarKind
			o.notify()
		}
		return
	}
	if p.Hat != "" {
		if p.Hat == "none" {
			p.Hat = ""
		}
		if s.player.Hat != p.Hat {
			s.player.Hat = p.Hat
			o.notify()
		}
		return
	}
	if p.Pet != "" {
		if p.Pet == "none" {
			p.Pet = ""
		}
		if p.Pet != s.player.Pet {
			s.player.Pet = p.Pet
			o.notify()
		}
		return
	}
	if p.Pose != "" {
		switch p.Pose {
		case "stand":
			p.Pose = ""
		case "sit", "sleep", "dance":
		default:
			return
		}
		if p.Pose != s.player.Pose {
			s.player.Pose = p.Pose
			o.notify()
		}
		return
	}
	if p.AvatarColor != "" {
		if s.player.AvatarColor != p.AvatarColor {
			s.player.AvatarColor = p.AvatarColor
			o.notify()
		}
		return
	}
	if p.Raise != nil {
		if *p.Raise == (s.player.Hand != 0) {
			return
		}
		if *p.Raise {
			o.nextHand++
			s.player.Hand = o.nextHand
		} else {
			s.player.Hand = 0
		}
		o.notify()
		return
	}
	if p.Reaction != "" {
		o.react(s, p.Reaction, time.Now())
		return
	}
	if p.ConnectedRoom != nil {
		room := *p.ConnectedRoom
		if room == s.connectedRoom || room != "" && (s.grant == nil || s.grant.Room != room) {
			return
		}
		s.connectedRoom = room
	} else {
		switch p.Availability {
		case "available", "away", "focus":
		default:
			return
		}
		if s.player.Availability == p.Availability {
			return
		}
		s.player.Availability = p.Availability
	}
	o.notify()
}

func (s *session) connected() bool {
	return s.grant != nil && s.grant.Room == s.connectedRoom
}

// Under the room lock. Never include LiveKit identifiers in public presence.
func (o *office) visiblePlayers(viewer *session) []participant {
	players := make([]participant, 0, len(o.members))
	for _, s := range o.members {
		p := s.player
		if s.connected() {
			same := viewer.grant != nil && viewer.grant.Room == s.grant.Room
			if same || s.listening && !viewer.player.Guest {
				for _, id := range s.group {
					peer := o.members[id]
					if peer != s && peer != nil && peer.connected() && peer.grant.Room == s.grant.Room {
						p.TalkingWith = append(p.TalkingWith, id)
					}
				}
			}
		}
		players = append(players, p)
	}
	return players
}
