// Package floor describes the walkable cells of the prototype office.
package floor

type Cell struct {
	X int `json:"x"`
	Y int `json:"y"`
}

type Plan struct {
	Width, Height int
	Furniture     []int
}

func (p Plan) Walkable(c Cell) bool {
	return c.X >= 1 && c.X < p.Width-1 && c.Y >= 3 && c.Y < p.Height-1 && p.Furniture[c.Y*p.Width+c.X] == 0
}

func (p Plan) Step(c Cell, key string) Cell {
	next := c
	switch key {
	case "ArrowRight":
		next.X++
	case "ArrowLeft":
		next.X--
	case "ArrowUp":
		next.Y--
	case "ArrowDown":
		next.Y++
	default:
		return c
	}
	if !p.Walkable(next) {
		return c
	}
	return next
}

// Spawn near the rug center. Sharing a cell is allowed when it gets crowded.
func (p Plan) Spawn(occupied map[Cell]bool) Cell {
	center := Cell{10, 7}
	best, distance := center, p.Width*p.Width+p.Height*p.Height
	for y := 3; y < p.Height-1; y++ {
		for x := 1; x < p.Width-1; x++ {
			c := Cell{x, y}
			dx, dy := x-center.X, y-center.Y
			d := dx*dx + dy*dy
			if d < distance && !occupied[c] && p.Walkable(c) {
				best, distance = c, d
			}
		}
	}
	return best
}
