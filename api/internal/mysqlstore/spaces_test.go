package mysqlstore

import (
	"crypto/rand"
	"os"
	"testing"

	"dotopia/api/internal/space"
)

func TestHierarchy(t *testing.T) {
	if os.Getenv("DOTOPIA_TEST_MYSQL") != "1" {
		t.Skip("requires MySQL")
	}
	ctx := t.Context()
	s, err := Open(ctx, os.Getenv("MYSQL_PASSWORD"))
	if err != nil {
		t.Fatal("database unavailable")
	}
	defer s.Close()
	a, err := s.Create(ctx, rand.Text()+"@example.invalid", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer s.db.ExecContext(ctx, "DELETE FROM users WHERE id=?", a.ID)
	create := func(office, floor int64, name string) int64 {
		id, err := s.CreateSpace(ctx, a.ID, office, floor, name)
		if err != nil {
			t.Fatal(err)
		}
		return id
	}
	b, err := s.Create(ctx, rand.Text()+"@example.invalid", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer s.db.ExecContext(ctx, "DELETE FROM users WHERE id=?", b.ID)
	id := create(0, 0, "星の森")
	defer s.db.ExecContext(ctx, "DELETE FROM offices WHERE id=?", id)
	f := create(id, 0, "研究棟")
	room := create(id, f, "作戦会議")
	other := create(0, 0, "別館")
	defer s.db.ExecContext(ctx, "DELETE FROM offices WHERE id=?", other)
	all, err := s.Offices(ctx, a.ID)
	if err != nil || len(all) != 2 || all[0].Role != space.Owner || len(all[0].Floors) != 2 || len(all[0].Floors[1].Rooms) != 2 || all[0].Floors[1].Rooms[1].ID != room {
		t.Fatal(all, err)
	}
	if s.CanEnter(ctx, a.ID, room) != nil || s.CanEnter(ctx, -1, room) != space.ErrDenied {
		t.Fatal("room scope")
	}
	if _, err = s.CreateSpace(ctx, a.ID, other, f, "越境"); err != space.ErrDenied {
		t.Fatal("wrong parent")
	}
	if _, err = s.CreateSpace(ctx, -1, id, 0, "越境"); err != space.ErrDenied {
		t.Fatal("not a member")
	}
	if s.SetAdmin(ctx, a.ID, id, a.ID, false) != space.ErrDenied || s.SetAdmin(ctx, b.ID, id, b.ID, true) != space.ErrDenied {
		t.Fatal("invalid owner change")
	}
	if err := s.SetAdmin(ctx, a.ID, id, b.ID, true); err != nil {
		t.Fatal(err)
	}
	ids, err := s.Admins(ctx, a.ID, id)
	if err != nil || len(ids) != 1 || ids[0] != b.ID {
		t.Fatal(ids, err)
	}
	if s.SetAdmin(ctx, a.ID, id, b.ID, true) != space.ErrConflict {
		t.Fatal("duplicate")
	}
	if _, err := s.Admins(ctx, b.ID, id); err != space.ErrDenied {
		t.Fatal("exposed membership")
	}
	if s.SetAdmin(ctx, b.ID, id, b.ID, false) != space.ErrDenied {
		t.Fatal("admin managed members")
	}
	if _, err := s.CreateSpace(ctx, b.ID, id, f, "小部屋"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.CreateSpace(ctx, b.ID, other, 0, "越境"); err != space.ErrDenied {
		t.Fatal("cross office")
	}
	if s.CanEnter(ctx, b.ID, room) != nil || s.SetAdmin(ctx, a.ID, id, b.ID, false) != nil || s.CanEnter(ctx, b.ID, room) != space.ErrDenied {
		t.Fatal("revocation")
	}
}
