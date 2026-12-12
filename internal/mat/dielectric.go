package mat

import (
	"github.com/twenty-III/gort/internal/geom"
	"github.com/twenty-III/gort/internal/rgb"
	"github.com/twenty-III/gort/internal/world"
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

func (d Dielectric) Scatter(rayIn geom.Ray, hit world.Hit) (world.ScatterRecord, bool) {
	eta := d.RefractiveIdx
	if hit.FrontFace {
		eta = 1 / d.RefractiveIdx
	}

	return world.ScatterRecord{
		ScatteredRay: rayIn.Refract(hit.Point, hit.Normal, eta),
		Attenuation:  rgb.White,
	}, true
}
