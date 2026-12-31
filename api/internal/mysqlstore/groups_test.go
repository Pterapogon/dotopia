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

func TestGroupVisibilityAndUnread(t *testing.T) {
	ctx := t.Context()
	s, office, u := groupFixture(t)
	id, err := s.CreateGroup(ctx, u[1], office, "開発")
	if err != nil {
		t.Fatal(err)
	}
	post := func(actor int64, body string) {
		t.Helper()
		if _, err := s.PostGroup(ctx, actor, id, body); err != nil {
			t.Fatal(err)
		}
	}
	change := func(add bool) {
		t.Helper()
		if _, err := s.ChangeGroup(ctx, u[1], id, u[2], add); err != nil {
			t.Fatal(err)
		}
	}
	check := func(actor int64, count, unread int) {
		t.Helper()
		inbox, err := s.GroupInbox(ctx, actor)
		if err != nil || len(inbox) != count || (count > 0 && inbox[0].Unread != unread) {
			t.Fatal(inbox, err)
		}
	}
	post(u[1], "参加前")
	change(true)
	check(u[2], 1, 0)
	check(u[0], 0, 0)
	if _, err := s.GroupHistory(ctx, u[0], id, 0); err != space.ErrDenied {
		t.Fatal("owner access")
	}
	post(u[1], "🌱")
	post(u[2], "返信")
	check(u[1], 1, 1)
	check(u[2], 1, 1)
	page, err := s.GroupHistory(ctx, u[2], id, 0)
	if err != nil || len(page.Messages) != 2 || page.Messages[0].Body != "🌱" {
		t.Fatal("history", err)
	}
	if _, err = s.ReadGroup(ctx, u[2], id, 999); err != space.ErrDenied {
		t.Fatal("read future")
	}
	if ok, err := s.ReadGroup(ctx, u[2], id, 2); !ok || err != nil {
		t.Fatal("read", err)
	}
	check(u[2], 1, 0)
	check(u[1], 1, 1)
	change(false)
	check(u[2], 0, 0)
	if _, err = s.PostGroup(ctx, u[2], id, "不可"); err != space.ErrDenied {
		t.Fatal("post after removal")
	}
	post(u[1], "退出中")
	change(true)
	check(u[2], 1, 0)
	again, err := s.GroupHistory(ctx, u[2], id, 0)
	if err != nil || again.Joined == page.Joined || len(again.Messages) != 0 {
		t.Fatal("history on rejoin")
	}
	older, err := s.GroupHistory(ctx, u[2], id, 1000)
	if err != nil || len(older.Messages) != 0 {
		t.Fatal("pagination bypass")
	}
}

func TestGroupFileMembership(t *testing.T) {
	ctx := t.Context()
	s, office, u := groupFixture(t)
	id, err := s.CreateGroup(ctx, u[1], office, "資料")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.ShareFile(ctx, u[0], id, "案.txt", []byte("x")); err != space.ErrDenied {
		t.Fatal(err)
	}
	share := func() {
		if _, err := s.ShareFile(ctx, u[1], id, "案.txt", []byte("abc")); err != nil {
			t.Fatal(err)
		}
	}
	change := func(add bool) {
		if _, err := s.ChangeGroup(ctx, u[1], id, u[2], add); err != nil {
			t.Fatal(err)
		}
	}
	denied := func(actor, seq int64) {
		if _, data, err := s.GroupFile(ctx, actor, id, seq); err != space.ErrDenied || len(data) != 0 {
			t.Fatal("disclosed file")
		}
	}
	share()
	change(true)
	denied(u[2], 1)
	share()
	denied(u[0], 2)
	page, err := s.GroupHistory(ctx, u[2], id, 0)
	if err != nil || len(page.Messages) != 1 || page.Messages[0].FileBytes != 3 {
		t.Fatal("metadata", err)
	}
	name, data, err := s.GroupFile(ctx, u[2], id, 2)
	if err != nil || name != "案.txt" || string(data) != "abc" {
		t.Fatal("download", err)
	}
	change(false)
	denied(u[2], 2)
	change(true)
	denied(u[2], 2)
}

func TestRemoveGroupFile(t *testing.T) {
	ctx := t.Context()
	s, office, u := groupFixture(t)
	id, err := s.CreateGroup(ctx, u[1], office, "資料")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.ChangeGroup(ctx, u[1], id, u[2], true); err != nil {
		t.Fatal(err)
	}
	if _, err = s.ShareFile(ctx, u[2], id, "案.txt", []byte("abc")); err != nil {
		t.Fatal(err)
	}
	if _, err = s.PostGroup(ctx, u[2], id, "続き"); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		actor, seq int64
		want       error
	}{
		{u[1], 1, space.ErrDenied}, {u[2], 2, space.ErrDenied}, {u[2], 1, nil}, {u[2], 1, space.ErrDenied},
	} {
		if _, err := s.RemoveFile(ctx, tc.actor, id, tc.seq); err != tc.want {
			t.Fatal("removal", err)
		}
	}
	if _, _, err = s.GroupFile(ctx, u[1], id, 1); err != space.ErrDenied {
		t.Fatal("still downloadable")
	}
	page, err := s.GroupHistory(ctx, u[1], id, 0)
	if err != nil || len(page.Messages) != 2 || !page.Messages[0].FileRemoved || page.Messages[0].Body != "" || page.Messages[1].Body != "続き" {
		t.Fatal("history changed", err)
	}
}
