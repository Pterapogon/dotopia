package main

import "time"

// Called under the room lock. Keep only the latest reaction per connection.
func (o *office) react(s *session, code string, now time.Time) {
	switch code {
	case "wave", "clap", "like", "heart", "laugh", "surprise":
	default:
		return
	}
	if now.Sub(s.lastReaction) < time.Second {
		return
	}
	s.lastReaction = now
	s.player.Reaction = code
	o.notify()
	id := s.player.ID
	time.AfterFunc(3*time.Second, func() { o.clearReaction(id, now) })
}

func (o *office) clearReaction(id int, sent time.Time) {
	o.mu.Lock()
	defer o.mu.Unlock()
	if s := o.members[id]; s != nil && s.lastReaction == sent {
		s.player.Reaction = ""
		o.notify()
	}
}
