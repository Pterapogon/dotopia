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

func TestAvatarAcrossSessions(t *testing.T) {
	store, _, ids := groupFixture(t)
	ctx := t.Context()
	svc, err := account.New(store)
	if err != nil {
		t.Fatal(err)
	}
	start := func(id int64) string {
		token, err := svc.Start(ctx, account.User{ID: id})
		if err != nil {
			t.Fatal(err)
		}
		return token
	}
	first, other := start(ids[0]), start(ids[1])
	for _, a := range []account.Avatar{{Outfit: "overalls"}, {HairColor: "silver"}, {AvatarKind: "robot"}, {HairStyle: "bob"}, {AvatarKind: "human"}, {Hat: "bow"}, {Pet: "cat"}, {AvatarColor: "sky"}, {Pet: "bunny"}} {
		if err := store.SaveAvatar(ctx, ids[0], a); err != nil {
			t.Fatal(err)
		}
	}
	if err := store.SaveDisplayName(ctx, ids[0], "月"); err != nil {
		t.Fatal(err)
	}
	for _, token := range []string{first, start(ids[0])} {
		u, err := svc.Current(ctx, token)
		if err != nil || u.Outfit != "overalls" || u.AvatarColor != "sky" || u.Pet != "bunny" || u.AvatarKind != "human" || u.HairStyle != "bob" || u.HairColor != "silver" || u.Hat != "bow" || u.DisplayName != "月" {
			t.Fatal("settings not restored")
		}
	}
	if u, err := svc.Current(ctx, other); err != nil || u.Avatar != (account.Avatar{}) {
		t.Fatal("other account changed")
	}
	if err := store.SaveAvatar(ctx, ids[0], account.Avatar{Pet: "none"}); err != nil {
		t.Fatal(err)
	}
	if u, err := svc.Current(ctx, first); err != nil || u.Pet != "" || u.Outfit != "overalls" || u.AvatarColor != "sky" {
		t.Fatal("pet removal")
	}
}

func TestUpgradeAvatars(t *testing.T) {
	if os.Getenv("DOTOPIA_TEST_MYSQL") != "1" {
		t.Skip("requires MySQL")
	}
	ctx := t.Context()
	s, err := Open(ctx, os.Getenv("MYSQL_PASSWORD"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	conn, err := s.db.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()

	// A session-local table shadows the real one for the lifetime of this connection.
	exec := func(query string) {
		t.Helper()
		if _, err := conn.ExecContext(ctx, query); err != nil {
			t.Fatal(err)
		}
	}
	exec("CREATE TEMPORARY TABLE avatars (user_id BIGINT PRIMARY KEY, color VARCHAR(16), pet VARCHAR(16))")
	exec("INSERT INTO avatars VALUES (1, 'mint', 'bunny')")
	check := func(want account.Avatar) {
		t.Helper()
		if err := upgradeAvatars(ctx, conn); err != nil {
			t.Fatal(err)
		}
		var got account.Avatar
		err := conn.QueryRowContext(ctx, "SELECT color,pet,kind,hat,hair_style,hair_color,outfit FROM avatars WHERE user_id=1").Scan(
			&got.AvatarColor, &got.Pet, &got.AvatarKind, &got.Hat, &got.HairStyle, &got.HairColor, &got.Outfit)
		if err != nil {
			t.Fatal(err)
		}
		if got != want {
			t.Fatalf("avatar after upgrade = %+v, want %+v", got, want)
		}
	}
	want := account.Avatar{AvatarColor: "mint", Pet: "bunny"}
	check(want)
	exec("UPDATE avatars SET outfit='coat', kind='human', hat='bow', hair_style='bob', hair_color='silver' WHERE user_id=1")
	want.Outfit = "coat"
	want.AvatarKind, want.Hat, want.HairStyle, want.HairColor = "human", "bow", "bob", "silver"
	check(want)
}
