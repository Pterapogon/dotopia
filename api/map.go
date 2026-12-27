package main

import (
	"dotopia/api/internal/floor"
	"encoding/json"
	"fmt"
)

func parseMap(data []byte) (floor.Plan, error) {
	var m struct {
		Width, Height int
		Layers        []struct {
			Name string
			Data []int
		}
	}
	if err := json.Unmarshal(data, &m); err != nil {
		return floor.Plan{}, err
	}
	for _, layer := range m.Layers {
		if layer.Name == "Furniture" && m.Width == 22 && m.Height == 12 && len(layer.Data) == m.Width*m.Height {
			plan := floor.Plan{Width: m.Width, Height: m.Height, Furniture: layer.Data}
			if plan.Walkable(floor.Cell{X: 10, Y: 7}) {
				return plan, nil
			}
		}
	}
	return floor.Plan{}, fmt.Errorf("invalid office map or blocked spawn")
}
