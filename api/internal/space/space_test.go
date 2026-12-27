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
