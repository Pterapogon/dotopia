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
	guest := rand.Text()
	if s.Apply(ctx, link, guest, " ") != space.ErrName {
		t.Fatal("blank name")
	}
	if err := s.Apply(ctx, link, guest, " 星 "); err != nil {
		t.Fatal(err)
	}
	if s.Apply(ctx, link, rand.Text(), "別人") != space.ErrDenied {
		t.Fatal("link reused")
	}
	list, err := s.Pending(ctx, u.ID)
	if err != nil || len(list) != 1 || list[0].Name != "星" || list[0].Room != floor.Rooms[0].Name {
		t.Fatal(list, err)
	}
	id := list[0].ID
	if s.Decide(ctx, -1, id, true) != space.ErrDenied {
		t.Fatal("wrong host")
	}
	if err := s.Decide(ctx, u.ID, id, false); err != nil {
		t.Fatal(err)
	}
	if s.Decide(ctx, u.ID, id, true) != space.ErrDenied {
		t.Fatal("rejected request changed")
	}
}
