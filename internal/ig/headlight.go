package ig

import (
	"github.com/twenty-III/gort/internal/geom"
	"github.com/twenty-III/gort/internal/rgb"
	"github.com/twenty-III/gort/internal/world"
)

type Headlight struct{}

func (Headlight) Li(r geom.Ray, w *world.World) rgb.Color {
	hit, m, ok := w.Intersect(r, hitRange)
	if !ok {
		return w.Background(r)
	}

	sr, _ := m.Scatter(r, hit)
	facing := max(0, -hit.Normal.Dot(r.Dir.Unit()))
	return sr.Attenuation.Scale(facing)
}
