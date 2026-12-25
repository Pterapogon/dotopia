package main

import (
	"encoding/json"
	"testing"
)

func TestMapValidation(t *testing.T) {
	tiles := make([]int, 22*12)
	parse := func() error {
		data, err := json.Marshal(map[string]any{"width": 22, "height": 12, "layers": []any{map[string]any{"name": "Furniture", "data": tiles}}})
		if err != nil {
			t.Fatal(err)
		}
		_, err = parseMap(data)
		return err
	}
	if err := parse(); err != nil {
		t.Fatal(err)
	}
	tiles[7*22+10] = 1
	if parse() == nil {
		t.Fatal("blocked spawn accepted")
	}
	tiles = tiles[:10]
	if parse() == nil {
		t.Fatal("truncated layer accepted")
	}
}
