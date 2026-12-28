package ig

import (
	"github.com/twenty-III/gort/internal/geom"
	"github.com/twenty-III/gort/internal/rgb"
	"github.com/twenty-III/gort/internal/world"
)

type PathTracer struct {
	MaxDepth int
}

func NewPathTracer(maxDepth int) PathTracer {
	return PathTracer{MaxDepth: maxDepth}
}

func (p PathTracer) Li(r geom.Ray, w *world.World) rgb.Color {
	att := rgb.White

	for range p.MaxDepth {
		hit, m, ok := w.Intersect(r, hitRange)
		if !ok {
			return w.Background(r).Mul(att)
		}

		sr, ok := m.Scatter(r, hit)
		if !ok {
			return rgb.Black
		}

		r = sr.Ray
		att = att.Mul(sr.Attenuation)
		if att.IsNearZero() {
			return rgb.Black
		}
	}

	return rgb.Black
}
