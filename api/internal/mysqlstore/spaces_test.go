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
}
