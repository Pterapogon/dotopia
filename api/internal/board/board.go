// Package board manages a temporary drawing shared by a fixed set of callers.
package board

import "slices"

const MaxStrokes = 80
const MaxPoints = 160

type Stroke struct {
	Author int   `json:"author"`
	Color  int   `json:"color"`
	Points []int `json:"points"`
}

type Board struct {
	Revision int      `json:"revision"`
	Strokes  []Stroke `json:"strokes"`
}

// Apply replaces the slice so older snapshots remain safe to serialize.
func (b *Board) Apply(actor int, action string, color int, points []int) bool {
	switch action {
	case "draw":
		if len(b.Strokes) >= MaxStrokes || color < 0 || color > 3 || len(points) < 2 || len(points) > 2*MaxPoints || len(points)%2 != 0 {
			return false
		}
		for i, n := range points {
			if n < 0 || n > 960 || (i%2 == 1 && n > 540) {
				return false
			}
		}
		b.Strokes = append(slices.Clip(b.Strokes), Stroke{actor, color, slices.Clone(points)})
	case "undo":
		index := -1
		for i := len(b.Strokes) - 1; i >= 0; i-- {
			if b.Strokes[i].Author == actor {
				index = i
				break
			}
		}
		if index < 0 {
			return false
		}
		b.Strokes = append(slices.Clip(b.Strokes[:index]), b.Strokes[index+1:]...)
	default:
		return false
	}
	b.Revision++
	return true
}
