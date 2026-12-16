package mat

import (
	"github.com/twenty-III/gort/internal/geom"
	"github.com/twenty-III/gort/internal/rgb"
	"github.com/twenty-III/gort/internal/shape"
)

type Metal struct {
	Fuzz   float64
	Albedo rgb.Color
}

func NewMetal(fuzz float64, albedo rgb.Color) Metal {
	return Metal{fuzz, albedo}
}

func (m Metal) Scatter(rayIn geom.Ray, hit shape.Hit) (Scatter, bool) {
	reflected := rayIn.Reflect(hit.Point, hit.Normal)
	scattered := geom.Ry(hit.Point, reflected.Dir.Unit().Add(geom.RandomUnitVec3().Scale(m.Fuzz)))

	return Scatter{
		Ray:         scattered,
		Attenuation: m.Albedo,
	}, hit.Normal.Dot(scattered.Dir) > 0
}
