package sm

import (
	"github.com/twenty-III/gort/internal/geom"
	"github.com/twenty-III/gort/internal/rgb"
)

type Stratified struct {
	grid int
}

func NewStrat(grid int) Stratified {
	return Stratified{grid}
}

func (s Stratified) Sm(x, y int, p Painter) rgb.Color {
	inv := 1 / float64(s.grid)
	sum := rgb.Black

	for sy := range s.grid {
		for sx := range s.grid {
			ox := float64(x) - 0.5 + (float64(sx)+geom.RandFloat64())*inv
			oy := float64(y) - 0.5 + (float64(sy)+geom.RandFloat64())*inv
			sum = sum.Add(p(ox, oy))
		}
	}

	return sum.Scale(inv * inv)
}
