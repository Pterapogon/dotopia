package main

import (
	"time"

	"dotopia/api/internal/conversation"
)

type privateCommand struct {
	Action  string `json:"action"`
	ID      int    `json:"id"`
	Targets []int  `json:"targets"`
}

func (o *office) privateAction(id int, cmd privateCommand) {
	o.mu.Lock()
	defer o.mu.Unlock()
	s := o.members[id]
	if !o.voice.enabled() || s == nil {
		return
	}
	now := time.Now()
	ok := false
	switch cmd.Action {
	case "invite":
		ok = o.calls.Start(id, cmd.Targets, func(peer int) bool {
			p := o.members[peer]
			return p != nil && !p.listening
		}, now)
		if ok {
			callID := o.calls.ViewFor(id).ID
			time.AfterFunc(conversation.InvitationTTL, func() {
				o.mu.Lock()
				defer o.mu.Unlock()
				if o.calls.Expire(id, callID, time.Now()) {
					o.notify()
				}
			})
		}
	case "accept":
		ok = o.calls.Accept(id, cmd.ID, now)
	case "leave":
		ok = o.calls.Leave(id, cmd.ID)
	}
	s.privateFailed = !ok
	if ok {
		o.notify()
		return
	}
	select {
	case s.changed <- struct{}{}:
	default:
	}
}
