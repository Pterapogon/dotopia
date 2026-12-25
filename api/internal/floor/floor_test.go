package floor

import "testing"

func TestWalls(t *testing.T) {
	p := Plan{22, 12, make([]int, 264)}
	for key, c := range map[string]Cell{"ArrowUp": {7, 3}, "ArrowLeft": {1, 7}, "ArrowRight": {20, 7}, "ArrowDown": {7, 10}} {
		if p.Step(c, key) != c {
			t.Fatal(key)
		}
	}
}
