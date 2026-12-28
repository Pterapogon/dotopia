package mysqlstore

import (
	"crypto/rand"
	"dotopia/api/internal/space"
	"os"
	"testing"
)

func TestInvitations(t *testing.T) {
	if os.Getenv("DOTOPIA_TEST_MYSQL") != "1" {
		t.Skip("requires MySQL")
	}
	ctx := t.Context()
	s, err := Open(ctx, os.Getenv("MYSQL_PASSWORD"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	u, err := s.Create(ctx, rand.Text()+"@example.invalid", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer s.db.ExecContext(ctx, "DELETE FROM users WHERE id=?", u.ID)
	office, err := s.CreateSpace(ctx, u.ID, 0, 0, "工房")
	if err != nil {
		t.Fatal(err)
	}
	defer s.db.ExecContext(ctx, "DELETE FROM offices WHERE id=?", office)
	offices, err := s.Offices(ctx, u.ID)
	if err != nil {
		t.Fatal(err)
	}
	floor := offices[0].Floors[0]
	scope := space.Scope{Office: office, Floor: floor.ID, Room: floor.Rooms[0].ID}
	if s.Invite(ctx, -1, scope, rand.Text()) != space.ErrDenied {
		t.Fatal("outsider")
	}
	bad := scope
	bad.Floor = -1
	if s.Invite(ctx, u.ID, bad, rand.Text()) != space.ErrDenied {
		t.Fatal("bad scope")
	}
	link := rand.Text()
	if err := s.Invite(ctx, u.ID, scope, link); err != nil {
		t.Fatal(err)
	}
}
