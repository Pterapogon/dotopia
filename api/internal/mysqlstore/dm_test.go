package mysqlstore

import (
	"crypto/rand"
	"dotopia/api/internal/dm"
	"dotopia/api/internal/space"
	"os"
	"testing"
)

func TestDirectMessages(t *testing.T) {
	if os.Getenv("DOTOPIA_TEST_MYSQL") != "1" {
		t.Skip("requires MySQL")
	}
	ctx := t.Context()
	s, err := Open(ctx, os.Getenv("MYSQL_PASSWORD"))
	if err != nil {
		t.Fatal("database unavailable")
	}
	defer s.Close()
	var ids []int64
	for range 3 {
		u, err := s.Create(ctx, rand.Text()+"@example.invalid", nil)
		if err != nil {
			t.Fatal(err)
		}
		defer s.db.ExecContext(ctx, "DELETE FROM users WHERE id=?", u.ID)
		ids = append(ids, u.ID)
	}
	office, err := s.CreateSpace(ctx, ids[0], 0, 0, "工房")
	if err != nil {
		t.Fatal(err)
	}
	defer s.db.ExecContext(ctx, "DELETE FROM offices WHERE id=?", office)
	a := dm.Pair{Office: office, Self: ids[1], Peer: ids[2]}
	b := dm.Pair{Office: office, Self: a.Peer, Peer: a.Self}
	if s.SendDM(ctx, a, "不可") != space.ErrDenied {
		t.Fatal("nonmember")
	}
	for _, id := range ids[1:] {
		if err := s.SetAdmin(ctx, ids[0], office, id, true); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.SendDM(ctx, a, "最初🌱"); err != nil {
		t.Fatal(err)
	}
	for range dm.PageSize {
		if err := s.SendDM(ctx, b, "返信"); err != nil {
			t.Fatal(err)
		}
	}
	page, err := s.History(ctx, a, 0)
	if err != nil || !page.More || len(page.Messages) != dm.PageSize || page.Messages[0].Sender != b.Self {
		t.Fatal("page", err)
	}
	older, err := s.History(ctx, b, page.Messages[0].ID)
	if err != nil || older.More || len(older.Messages) != 1 || older.Messages[0].Body != "最初🌱" {
		t.Fatal("older", err)
	}
	other, err := s.History(ctx, dm.Pair{Office: office, Self: ids[0], Peer: a.Peer}, 0)
	if err != nil || len(other.Messages) != 0 {
		t.Fatal("owner saw others' messages")
	}
	if err := s.SetAdmin(ctx, ids[0], office, a.Peer, false); err != nil {
		t.Fatal(err)
	}
	if _, err := s.History(ctx, a, 0); err != space.ErrDenied {
		t.Fatal("revoked")
	}
}
