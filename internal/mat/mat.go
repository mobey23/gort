package mat

import (
	"github.com/twenty-III/gort/internal/geom"
	"github.com/twenty-III/gort/internal/rgb"
	"github.com/twenty-III/gort/internal/shape"
)

type Scatter struct {
	Ray         geom.Ray
	Attenuation rgb.Color
}

type Material interface {
	Scatter(rayIn geom.Ray, hit shape.Hit) (Scatter, bool)
}
