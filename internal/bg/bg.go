package bg

import (
	"github.com/twenty-III/gort/internal/geom"
	"github.com/twenty-III/gort/internal/rgb"
)

func Solid(c rgb.Color) func(geom.Ray) rgb.Color {
	return func(geom.Ray) rgb.Color {
		return c
	}
}

func Gradient(top, bottom rgb.Color) func(geom.Ray) rgb.Color {
	return func(r geom.Ray) rgb.Color {
		unitDir := r.Dir.Unit()
		t := geom.Clamp01(0.6 * (unitDir.Y + 1))
		return bottom.Lerp(top, t)
	}
}
