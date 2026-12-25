package film

import (
	"image"
	"image/color"
	"math"

	"github.com/twenty-III/gort/internal/rgb"
)

type Film struct {
	width  int
	height int
	pixels []rgb.Color
}

func New(width, height int) *Film {
	return &Film{
		width:  width,
		height: height,
		pixels: make([]rgb.Color, width*height),
	}
}

func (f *Film) Set(x, y int, c rgb.Color) {
	f.pixels[y*f.width+x] = c
}

func (f *Film) At(x, y int) rgb.Color {
	return f.pixels[y*f.width+x]
}

// Develop makes a displayable image. It does not change the film.
func (f *Film) Develop(tone ToneMapper) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, f.width, f.height))
	for y := range f.height {
		for x := range f.width {
			c := gamma(tone(f.At(x, y)).Clamp01())
			img.SetNRGBA(x, y, color.NRGBA{to8(c.R), to8(c.G), to8(c.B), 255})
		}
	}
	return img
}

// gamma encodes linear light for display (gamma 2.0). c must not be negative.
func gamma(c rgb.Color) rgb.Color {
	return rgb.RGB(math.Sqrt(c.R), math.Sqrt(c.G), math.Sqrt(c.B))
}

func to8(val float64) uint8 {
	return uint8(math.Round(255 * val))
}
