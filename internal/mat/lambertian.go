package mat

import (
	"github.com/twenty-III/gort/internal/geom"
	"github.com/twenty-III/gort/internal/rgb"
	"github.com/twenty-III/gort/internal/shape"
)

type Lambertian struct {
	Attenuation rgb.Color
}

func NewLambertian(attenuation rgb.Color) Lambertian {
	return Lambertian{attenuation}
}

func (l Lambertian) Scatter(rayIn geom.Ray, hit shape.Hit) (Scatter, bool) {
	randomUnitVec := geom.RandomUnitVec3()
	newDir := hit.Normal.Add(randomUnitVec)
	if newDir.IsNearZero() {
		newDir = hit.Normal
	}

	return Scatter{
		Ray:         geom.Ry(hit.Point, newDir),
		Attenuation: l.Attenuation,
	}, true
}
