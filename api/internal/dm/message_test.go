package dm

import (
	"strings"
	"testing"
)

func TestBody(t *testing.T) {
	if v, err := Body("　こんにちは\n🌱  "); err != nil || v != "こんにちは\n🌱" {
		t.Fatal(err)
	}
	if _, err := Body(strings.Repeat("星", 500)); err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{"  ", "\x00", "\xff", strings.Repeat("星", 501)} {
		if _, err := Body(s); err != ErrBody {
			t.Fatal("invalid body")
		}
	}
	if (Pair{1, 2, 2}).Valid() || (Pair{0, 1, 2}).Valid() {
		t.Fatal("invalid thread")
	}
}
