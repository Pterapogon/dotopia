package account

import (
	"strings"
	"testing"
)

func TestAddress(t *testing.T) {
	got, err := Address(" Alice+office@Example.COM ")
	if err != nil || got != "alice+office@example.com" {
		t.Error(got)
	}
	for _, s := range []string{"", "missing", "Alice <a@example.org>", "a@b,c@d", "a@b\na@b", strings.Repeat("x", 255) + "@example.org"} {
		if _, err := Address(s); err == nil {
			t.Error("accepted invalid address")
		}
	}
}

func TestPasswordLengths(t *testing.T) {
	for _, n := range []int{11, 12, 24, 25} {
		if (ValidatePassword(strings.Repeat("猫", n)) == nil) != (n == 12 || n == 24) {
			t.Error(n)
		}
	}
	if ValidatePassword(strings.Repeat(" ", 12)) == nil {
		t.Error("blank")
	}
}
