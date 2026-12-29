package main

import (
	"slices"
	"time"
)

const (
	knockInterval = 10 * time.Second
	knockTTL      = 30 * time.Second
	inboxLimit    = 5
)

type knockCommand struct {
	Action string `json:"action"`
	Target int    `json:"target"`
	ID     int    `json:"id"`
}

type knockNotice struct {
	Confirmed bool `json:"confirmed,omitempty"`
	ID        int  `json:"id"`
	From      int  `json:"from"`
	expires   time.Time
}

type knockReceipt struct {
	ID     int    `json:"id"`
	Target int    `json:"target"`
	Status string `json:"status"`
}

// Only wake the two endpoints. Knocks must not trigger room-wide broadcasts.
func (s *session) wake() {
	select {
	case s.changed <- struct{}{}:
	default:
	}
}

func (o *office) knock(actor int, cmd knockCommand, now time.Time) {
	o.mu.Lock()
	defer o.mu.Unlock()
	s := o.members[actor]
	if s == nil {
		return
	}
	switch cmd.Action {
	case "send":
		if now.Sub(s.lastKnock) < knockInterval {
			return
		}
		target := o.members[cmd.Target]
		s.lastKnock = now
		o.nextKnock++
		id := o.nextKnock
		status := "unavailable"
		if target != nil && actor != cmd.Target && target.acceptsKnock(actor) {
			target.inbox = append(target.inbox, knockNotice{ID: id, From: actor, expires: now.Add(knockTTL)})
			status = "sent"
			target.wake()
			time.AfterFunc(knockTTL, func() { o.expireKnock(cmd.Target, id) })
		}
		s.receipt = &knockReceipt{ID: id, Target: cmd.Target, Status: status}
		s.wake()
		time.AfterFunc(knockInterval, func() {
			o.mu.Lock()
			defer o.mu.Unlock()
			if sender := o.members[actor]; sender != nil && sender.receipt != nil && sender.receipt.ID == id {
				sender.receipt = nil
				sender.wake()
			}
		})
	case "confirm", "dismiss":
		i := slices.IndexFunc(s.inbox, func(k knockNotice) bool { return k.ID == cmd.ID })
		if i < 0 {
			return
		}
		notice := s.inbox[i]
		s.inbox = slices.Delete(s.inbox, i, i+1)
		s.wake()
		if !notice.Confirmed && cmd.Action == "confirm" && now.Before(notice.expires) {
			sender := o.members[notice.From]
			if sender != nil {
				sender.inbox = append(sender.inbox, knockNotice{ID: notice.ID, From: actor, Confirmed: true})
				sender.wake()
				time.AfterFunc(knockTTL, func() { o.expireKnock(notice.From, notice.ID) })
			}
		}
	}
}

func (s *session) acceptsKnock(actor int) bool {
	count := 0
	for _, k := range s.inbox {
		if k.Confirmed {
			continue
		}
		if k.From == actor {
			return false
		}
		count++
	}
	return count < inboxLimit
}

func (o *office) expireKnock(target, id int) {
	o.mu.Lock()
	defer o.mu.Unlock()
	if s := o.members[target]; s != nil {
		s.inbox = slices.DeleteFunc(s.inbox, func(k knockNotice) bool { return k.ID == id })
		s.wake()
	}
}

func (o *office) removeSender(id int) {
	for _, s := range o.members {
		s.inbox = slices.DeleteFunc(s.inbox, func(k knockNotice) bool { return k.From == id })
	}
}
