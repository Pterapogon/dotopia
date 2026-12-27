package main

import (
	"crypto/rand"
	"github.com/golang-jwt/jwt/v5"
	"testing"
	"time"
)

func TestVoiceScope(t *testing.T) {
	o := newOffice(testPlan())
	o.voice = issuer{rand.Text(), rand.Text() + rand.Text()}
	a, b, c := o.join(), o.join(), o.join()
	o.optIn(a.player.ID, true)
	if a.grant != nil {
		t.Fatal("solo grant")
	}
	o.optIn(b.player.ID, true)
	if a.grant == nil || b.grant == nil || a.grant.Room != b.grant.Room || o.state(c.player.ID).Grant != nil {
		t.Fatal("wrong recipient")
	}
	room := a.grant.Room
	token, err := jwt.Parse(a.grant.Token, func(*jwt.Token) (any, error) { return []byte(o.voice.secret), nil }, jwt.WithValidMethods([]string{"HS256"}), jwt.WithIssuer(o.voice.key), jwt.WithSubject("1"), jwt.WithExpirationRequired())
	if err != nil {
		t.Fatal("invalid grant")
	}
	video := token.Claims.(jwt.MapClaims)["video"].(map[string]any)
	sources := video["canPublishSources"].([]any)
	if video["room"] != room || len(sources) != 1 || sources[0] != "microphone" || video["canPublishData"] != false {
		t.Fatal("incorrect grants")
	}
	now := time.Now()
	o.move(a.player.ID, "ArrowDown", now)
	if a.grant.Room != room {
		t.Fatal("room changed in range")
	}
	o.move(a.player.ID, "ArrowDown", now.Add(time.Second))
	if a.grant != nil || b.grant != nil {
		t.Fatal("out of range")
	}
	o.move(a.player.ID, "ArrowUp", now.Add(2*time.Second))
	if a.grant == nil || a.grant.Room == room {
		t.Fatal("room reused")
	}
	o.optIn(a.player.ID, false)
	if a.grant != nil || b.grant != nil {
		t.Fatal("opt out failed")
	}
}

func TestNoVoiceBridge(t *testing.T) {
	o := newOffice(testPlan())
	o.voice = issuer{rand.Text(), rand.Text() + rand.Text()}
	for i := 0; i < 3; i++ {
		s := o.join()
		s.player.X, s.player.Y = 8+2*i, 7
		o.optIn(s.player.ID, true)
	}
	if o.state(3).Grant != nil {
		t.Fatal("distant peers connected through middle participant")
	}
	o.leave(1)
	if o.state(3).Grant == nil {
		t.Fatal("remaining neighbors not connected")
	}
}
