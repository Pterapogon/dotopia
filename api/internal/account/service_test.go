package account

import (
	"context"
	"crypto/rand"
	"testing"
	"time"
)

type memory struct {
	u       User
	hash    []byte
	digest  [32]byte
	expires time.Time
}

func (m *memory) Create(_ context.Context, email string, h []byte) (User, error) {
	if m.u.ID != 0 {
		return User{}, ErrConflict
	}
	m.u = User{ID: 1, Email: email}
	m.hash = h
	return m.u, nil
}
func (m *memory) Lookup(_ context.Context, email string) (User, []byte, error) {
	if email != m.u.Email {
		return User{}, nil, ErrDenied
	}
	return m.u, m.hash, nil
}
func (m *memory) Start(_ context.Context, _ int64, d [32]byte, expires time.Time) error {
	m.digest, m.expires = d, expires
	return nil
}
func (m *memory) Current(_ context.Context, d [32]byte, now time.Time) (User, error) {
	if d != m.digest || !now.Before(m.expires) {
		return User{}, ErrDenied
	}
	return m.u, nil
}
func (m *memory) Revoke(_ context.Context, d [32]byte) error {
	if d == m.digest {
		m.digest = [32]byte{}
	}
	return nil
}

func TestAccountLifecycle(t *testing.T) {
	ctx := t.Context()
	m := new(memory)
	s, err := New(m)
	if err != nil {
		t.Fatal(err)
	}
	password := rand.Text()
	u, err := s.Register(ctx, "Test@example.org", password)
	if err != nil || string(m.hash) == password {
		t.Fatal("register")
	}
	if _, err = s.Register(ctx, u.Email, password); err != ErrConflict {
		t.Fatal("duplicate")
	}
	for _, email := range []string{u.Email, "unknown@example.org"} {
		if _, err = s.Login(ctx, email, rand.Text()); err != ErrDenied {
			t.Fatal("bad login")
		}
	}
	if got, err := s.Login(ctx, u.Email, password); err != nil || got != u {
		t.Fatal("login")
	}
	key, err := s.Start(ctx, u)
	if err != nil {
		t.Fatal(err)
	}
	if got, err := s.Current(ctx, key); err != nil || got != u {
		t.Fatal("session")
	}
	if _, err = s.Current(ctx, rand.Text()); err != ErrDenied {
		t.Fatal("wrong session")
	}
	if err = s.Revoke(ctx, key); err != nil {
		t.Fatal(err)
	}
	if _, err = s.Current(ctx, key); err != ErrDenied {
		t.Fatal("revoked")
	}
	key, _ = s.Start(ctx, u)
	m.expires = time.Now().Add(-time.Second)
	if _, err = s.Current(ctx, key); err != ErrDenied {
		t.Fatal("expired")
	}
}
