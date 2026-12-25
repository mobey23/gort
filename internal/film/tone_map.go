package film

import "github.com/twenty-III/gort/internal/rgb"

type ToneMapper func(rgb.Color) rgb.Color

func Reinhard(c rgb.Color) rgb.Color {
	return rgb.RGB(reinhard(c.R), reinhard(c.G), reinhard(c.B))
}

func reinhard(v float64) float64 {
	v = max(0, v)
	return v / (1 + v)
}
