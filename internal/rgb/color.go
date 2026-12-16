package rgb

import (
	"math"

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
	return RGB(clamp01(c.R), clamp01(c.G), clamp01(c.B))
}

func (c Color) ToneMap() Color {
	return RGB(reinhard(c.R), reinhard(c.G), reinhard(c.B))
}

func (c Color) Gamma() Color {
	return RGB(math.Sqrt(max(0, c.R)), math.Sqrt(max(0, c.G)), math.Sqrt(max(0, c.B)))
}

func clamp01(v float64) float64 {
	return max(0, min(1, v))
}

func reinhard(v float64) float64 {
	v = max(0, v)
	return v / (1 + v)
}
