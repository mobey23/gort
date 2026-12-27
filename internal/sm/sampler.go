package sm

import (
	"github.com/twenty-III/gort/internal/rgb"
)

type Painter func(sx, sy float64) rgb.Color

type Sampler interface {
	Sm(x, y int, p Painter) rgb.Color
}
