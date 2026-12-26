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
	if err = s.Revoke(ctx, token); err != nil {
		t.Fatal("logout")
	}
	if _, err = s.Current(ctx, token); err != account.ErrDenied {
		t.Fatal("revoked")
	}
}
