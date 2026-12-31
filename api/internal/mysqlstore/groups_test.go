package mysqlstore

import (
	"crypto/rand"
	"os"
	"testing"

	"dotopia/api/internal/space"
)

func groupFixture(t *testing.T) (*Store, int64, []int64) {
	t.Helper()
	if os.Getenv("DOTOPIA_TEST_MYSQL") != "1" {
		t.Skip("requires MySQL")
	}
	ctx := t.Context()
	s, err := Open(ctx, os.Getenv("MYSQL_PASSWORD"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	var ids []int64
	for range 4 {
		u, err := s.Create(ctx, rand.Text()+"@example.invalid", nil)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { s.db.Exec("DELETE FROM users WHERE id=?", u.ID) })
		ids = append(ids, u.ID)
	}
	office, err := s.CreateSpace(ctx, ids[0], 0, 0, "星空")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.db.Exec("DELETE FROM offices WHERE id=?", office) })
	for _, id := range ids[1:3] {
		if err := s.SetAdmin(ctx, ids[0], office, id, true); err != nil {
			t.Fatal(err)
		}
	}
	return s, office, ids
}

func TestGroupMembers(t *testing.T) {
	ctx := t.Context()
	s, office, u := groupFixture(t)
	if _, err := s.CreateGroup(ctx, u[3], office, "不可"); err != space.ErrDenied {
		t.Fatal(err)
	}
	id, err := s.CreateGroup(ctx, u[1], office, "開発")
	if err != nil {
		t.Fatal(err)
	}
	change := func(actor, target int64, add bool, want error) {
		t.Helper()
		if _, err := s.ChangeGroup(ctx, actor, id, target, add); err != want {
			t.Fatal(err)
		}
	}
	change(u[1], u[3], true, space.ErrDenied)
	change(u[1], u[2], true, nil)
	change(u[2], u[0], true, space.ErrDenied)
	change(u[0], u[1], false, space.ErrDenied)
	if err := s.SetAdmin(ctx, u[0], office, u[1], false); err != nil {
		t.Fatal(err)
	}
	change(u[1], u[0], true, space.ErrDenied)
	change(u[2], u[0], true, nil)
	change(u[2], u[2], false, nil)
	change(u[0], u[2], true, nil)
}
