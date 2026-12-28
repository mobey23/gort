package rgb

import (
	"github.com/twenty-III/gort/internal/geom"
)

type Color struct {
	R, G, B float64
}

func RGB(r, g, b float64) Color {
	return Color{R: r, G: g, B: b}
}

func Random() Color {
	return RGB(geom.RandFloat64(), geom.RandFloat64(), geom.RandFloat64())
}

func RandomRange(a, b float64) Color {
	return RGB(geom.RandFloat64Range(a, b), geom.RandFloat64Range(a, b), geom.RandFloat64Range(a, b))
}

func (c Color) Add(o Color) Color {
	return RGB(c.R+o.R, c.G+o.G, c.B+o.B)
}

func (c Color) Mul(o Color) Color {
	return RGB(c.R*o.R, c.G*o.G, c.B*o.B)
}

func (c Color) Scale(f float64) Color {
	return RGB(f*c.R, f*c.G, f*c.B)
}

func (c Color) Lerp(to Color, t float64) Color {
	return c.Scale(1 - t).Add(to.Scale(t))
}

func (c Color) Clamp01() Color {
	return RGB(geom.Clamp01(c.R), geom.Clamp01(c.G), geom.Clamp01(c.B))
}

func (c Color) IsNearZeroEps(eps float64) bool {
	return geom.IsNearZeroEps(c.R, eps) &&
		geom.IsNearZeroEps(c.G, eps) &&
		geom.IsNearZeroEps(c.B, eps)
}

func (c Color) IsNearZero() bool {
	return c.IsNearZeroEps(geom.Eps)
}
