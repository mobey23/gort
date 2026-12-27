package mat

import (
	"github.com/twenty-III/gort/internal/geom"
	"github.com/twenty-III/gort/internal/rgb"
	"github.com/twenty-III/gort/internal/shape"
)

const (
	MediumAir   = 1.0
	MediumWater = 1.33
)

type Dielectric struct {
	RefractiveIdx float64
}

func NewDielectric(refractiveIdx float64) Dielectric {
	return Dielectric{refractiveIdx}
}

func (d Dielectric) Scatter(rayIn geom.Ray, hit shape.Hit) (Scatter, bool) {
	eta := d.RefractiveIdx
	if hit.FrontFace {
		eta = 1 / d.RefractiveIdx
	}

	unitDir := rayIn.Dir.Unit()
	dir, ok := refract(unitDir, hit.Normal, eta)
	if !ok || reflectance(cosIncident(unitDir, hit.Normal), eta) > geom.RandFloat64() {
		dir = reflect(rayIn.Dir, hit.Normal)
	}

	return Scatter{
		Ray:         geom.Ry(hit.Point, dir),
		Attenuation: rgb.White,
	}, true
}
