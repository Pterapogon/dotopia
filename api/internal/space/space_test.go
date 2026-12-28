package space

import (
	"strings"
	"testing"
)

func TestPermissions(t *testing.T) {
	for role, want := range map[Role]bool{Owner: true, Admin: true, Guest: false, "": false, "unknown": false} {
		if role.CanEdit() != want || role.CanManageAdmins() != (role == Owner) {
			t.Error(role)
		}
	}
}

func TestNames(t *testing.T) {
	if got, err := Name("　企画室　"); err != nil || got != "企画室" {
		t.Fatal(got, err)
	}
	for _, s := range []string{" ", "a\nb", strings.Repeat("星", 61)} {
		if _, err := Name(s); err != ErrName {
			t.Error(s)
		}
	}
}

func TestInvite(t *testing.T) {
	for _, role := range []Role{Owner, Admin, Guest, ""} {
		if role.CanInvite() != (role == Owner || role == Admin) {
			t.Error(role)
		}
	}
	for scope, want := range map[Scope]bool{{}: false, {1, 0, 0}: true, {1, 2, 0}: true, {1, 2, 3}: true, {1, 0, 3}: false, {1, -2, 0}: false} {
		if scope.Valid() != want {
			t.Error(scope)
		}
	}
}

func TestUnapprovedCannotEnter(t *testing.T) {
	for _, status := range []string{"pending", "rejected", "issued", ""} {
		if (Visit{Status: status, Rooms: []Room{{ID: 1}}}).Allows(1) {
			t.Error(status)
		}
	}
}
func TestRoomScope(t *testing.T) {
	v := Visit{Status: "approved", Rooms: []Room{{ID: 1}}}
	if v.Allows(2) || !v.Allows(1) {
		t.Fatal("room boundary")
	}
}
