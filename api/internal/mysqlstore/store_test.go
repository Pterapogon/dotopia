package mysqlstore

import (
	"crypto/rand"
	"dotopia/api/internal/account"
	"os"
	"testing"
)

func TestStorage(t *testing.T) {
	if os.Getenv("DOTOPIA_TEST_MYSQL") != "1" {
		t.Skip("requires a local MySQL container")
	}
	ctx := t.Context()
	store, err := Open(ctx, os.Getenv("MYSQL_PASSWORD"))
	if err != nil {
		t.Fatal("database unavailable")
	}
	defer store.Close()
	s, err := account.New(store)
	if err != nil {
		t.Fatal(err)
	}
	password := rand.Text()
	u, err := s.Register(ctx, rand.Text()+"@example.invalid", password)
	if err != nil {
		t.Fatal("register")
	}
	defer store.db.ExecContext(ctx, "DELETE FROM users WHERE id=?", u.ID)
	if _, err = s.Register(ctx, u.Email, password); err != account.ErrConflict {
		t.Fatal("duplicate")
	}
	if got, err := s.Login(ctx, u.Email, password); err != nil || got != u {
		t.Fatal("login")
	}
	token, err := s.Start(ctx, u)
	if err != nil {
		t.Fatal("issue session")
	}
	if got, err := s.Current(ctx, token); err != nil || got != u {
		t.Fatal("lookup")
	}
	for _, name := range []string{"月の旅人", "星の旅人", ""} {
		if err := store.SaveDisplayName(ctx, u.ID, name); err != nil {
			t.Fatal(err)
		}
		if got, err := s.Current(ctx, token); err != nil || got.DisplayName != name || got.Email != u.Email {
			t.Fatal("profile lookup")
		}
	}
	if err = s.Revoke(ctx, token); err != nil {
		t.Fatal("logout")
	}
	if _, err = s.Current(ctx, token); err != account.ErrDenied {
		t.Fatal("revoked")
	}
}

func TestGoogleIsolation(t *testing.T) {
	if os.Getenv("DOTOPIA_TEST_MYSQL") != "1" {
		t.Skip("requires MySQL")
	}
	ctx := t.Context()
	s, err := Open(ctx, os.Getenv("MYSQL_PASSWORD"))
	if err != nil {
		t.Fatal("database unavailable")
	}
	defer s.Close()
	svc, err := account.New(s)
	if err != nil {
		t.Fatal(err)
	}
	local, err := svc.Register(ctx, rand.Text()+"@example.invalid", rand.Text())
	if err != nil {
		t.Fatal("setup")
	}
	defer s.db.ExecContext(ctx, "DELETE FROM users WHERE id=?", local.ID)
	sub := rand.Text()
	if _, err := s.Google(ctx, sub, local.Email); err != account.ErrConflict {
		t.Fatal("unverified link")
	}
	addr, err := account.Address(rand.Text() + "@example.invalid")
	if err != nil {
		t.Fatal(err)
	}
	u, err := s.Google(ctx, sub, addr)
	if err != nil {
		t.Fatal("google registration")
	}
	defer s.db.ExecContext(ctx, "DELETE FROM users WHERE id=?", u.ID)
	if again, err := s.Google(ctx, sub, local.Email); err != nil || again != u {
		t.Fatal("unstable subject")
	}
	if _, err := svc.Login(ctx, addr, rand.Text()); err != account.ErrDenied {
		t.Fatal("password accepted")
	}
}
