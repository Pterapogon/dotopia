package main

import (
	"context"
	"dotopia/api/internal/board"
	"dotopia/api/internal/conversation"
	"dotopia/api/internal/floor"
	"net/http"
	"sync"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
)

type participant struct {
	Pet         string `json:"pet,omitempty"`
	Pose        string `json:"pose,omitempty"`
	AvatarColor string `json:"avatarColor,omitempty"`
	Hand        int    `json:"hand,omitempty"`
	Reaction    string `json:"reaction,omitempty"`
	Identity
	Availability string `json:"availability"`
	TalkingWith  []int  `json:"talkingWith,omitempty"`
	floor.Cell
	ID int `json:"id"`
}

type session struct {
	board         *board.Board
	inbox         []knockNotice
	lastKnock     time.Time
	receipt       *knockReceipt
	lastReaction  time.Time
	connectedRoom string
	privateFailed bool
	listening     bool
	group         []int
	grant         *voiceGrant
	player        participant
	lastStep      time.Time
	changed       chan struct{}
}

type office struct {
	nextKnock int
	nextHand  int
	calls     conversation.Registry
	verify    verifyPlayer
	voice     issuer
	plan      floor.Plan
	mu        sync.Mutex
	nextID    int
	members   map[int]*session
}

func newOffice(plan floor.Plan) *office {
	return &office{plan: plan, members: make(map[int]*session)}
}

// Call under mu. A slow client needs only the latest snapshot.
func (o *office) notify() {
	o.regroup()
	for _, s := range o.members {
		select {
		case s.changed <- struct{}{}:
		default:
		}
	}
}

func (o *office) join() *session { return o.joinAs(Identity{}) }
func (o *office) joinAs(identity Identity) *session {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.nextID++
	occupied := make(map[floor.Cell]bool)
	for _, member := range o.members {
		occupied[member.player.Cell] = true
	}
	s := &session{player: participant{Identity: identity, Availability: "available", ID: o.nextID, Cell: o.plan.Spawn(occupied)}, changed: make(chan struct{}, 1)}
	o.members[o.nextID] = s
	o.notify()
	return s
}

func (o *office) leave(id int) {
	o.mu.Lock()
	defer o.mu.Unlock()
	if v := o.calls.ViewFor(id); v != nil {
		o.calls.Leave(id, v.ID)
	}
	delete(o.members, id)
	o.removeSender(id)
	o.notify()
}

type snapshot struct {
	Board          *board.Board       `json:"board,omitempty"`
	Knocks         []knockNotice      `json:"knocks,omitempty"`
	Receipt        *knockReceipt      `json:"receipt,omitempty"`
	Private        *conversation.View `json:"private,omitempty"`
	PrivateFailed  bool               `json:"privateFailed,omitempty"`
	Listening      bool               `json:"listening,omitempty"`
	VoiceAvailable bool               `json:"voiceAvailable"`
	Grant          *voiceGrant        `json:"grant,omitempty"`
	Self           int                `json:"self"`
	Players        []participant      `json:"players"`
}

func (o *office) state(id int) snapshot {
	o.mu.Lock()
	defer o.mu.Unlock()
	s := o.members[id]
	state := snapshot{Private: o.calls.ViewFor(id), PrivateFailed: s.privateFailed, Listening: s.listening, Self: id, VoiceAvailable: o.voice.enabled(), Grant: o.members[id].grant}
	state.Knocks = append([]knockNotice(nil), s.inbox...)
	state.Receipt = s.receipt
	if s.board != nil && s.grant != nil {
		copy := *s.board
		state.Board = &copy
	}
	state.Players = o.visiblePlayers(s)
	return state
}

func (o *office) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Header.Get("Origin") != "https://dotopia.jp" {
		http.Error(w, "invalid origin", http.StatusForbidden)
		return
	}
	identity, err := o.verify(r)
	if err != nil {
		spaceFailure(w, err)
		return
	}
	conn, err := websocket.Accept(w, r, nil)
	if err != nil {
		return
	}
	defer conn.CloseNow()
	conn.SetReadLimit(4096)
	s := o.joinAs(identity)
	id := s.player.ID
	defer o.leave(id)
	ctx, cancelRead := context.WithCancel(r.Context())
	defer cancelRead()
	go func() {
		defer cancelRead()
		for {
			var input struct {
				Board     *boardCommand   `json:"board"`
				Knock     *knockCommand   `json:"knock,omitempty"`
				Presence  *presenceUpdate `json:"presence,omitempty"`
				Private   *privateCommand `json:"private,omitempty"`
				Listening *bool           `json:"listening,omitempty"`
				Direction string          `json:"direction"`
			}
			if wsjson.Read(ctx, conn, &input) != nil {
				return
			}
			if input.Board != nil {
				o.draw(id, *input.Board)
				continue
			}
			if input.Knock != nil {
				o.knock(id, *input.Knock, time.Now())
				continue
			}
			if input.Presence != nil {
				o.updatePresence(id, *input.Presence)
				continue
			}
			if input.Private != nil {
				o.privateAction(id, *input.Private)
				continue
			}
			if input.Listening != nil {
				o.optIn(id, *input.Listening)
				continue
			}
			if !o.move(id, input.Direction, time.Now()) {
				return
			}
		}
	}()
	var sentRoom string
	var sentRevision int
	check := time.NewTicker(5 * time.Second)
	defer check.Stop()
	heartbeat := time.NewTicker(20 * time.Second)
	defer heartbeat.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-s.changed:
			write, cancel := context.WithTimeout(ctx, 5*time.Second)
			state := o.state(id)
			if state.Board != nil {
				if sentRoom == state.Grant.Room && sentRevision == state.Board.Revision {
					state.Board = nil
				} else {
					sentRoom, sentRevision = state.Grant.Room, state.Board.Revision
				}
			}
			err = wsjson.Write(write, conn, state)
			cancel()
		case <-check.C:
			latest, checkErr := o.verify(r)
			if checkErr != nil {
				return
			}
			o.refreshIdentity(id, latest)
		case <-heartbeat.C:
			ping, cancel := context.WithTimeout(ctx, 5*time.Second)
			err = conn.Ping(ping)
			cancel()
		}
		if err != nil {
			return
		}
	}
}

// The connection owns its ID. The client can request only a single step.
func (o *office) move(id int, key string, now time.Time) bool {
	o.mu.Lock()
	defer o.mu.Unlock()
	s := o.members[id]
	if s == nil {
		return false
	}
	// Allow for jitter around the 140 ms client animation.
	if now.Sub(s.lastStep) < 100*time.Millisecond {
		return true
	}
	switch key {
	case "ArrowUp", "ArrowDown", "ArrowLeft", "ArrowRight":
	default:
		return false
	}
	s.lastStep = now
	next := o.plan.Step(s.player.Cell, key)
	if next != s.player.Cell {
		s.player.Cell = next
		s.player.Pose = ""
		o.notify()
	}
	return true
}
