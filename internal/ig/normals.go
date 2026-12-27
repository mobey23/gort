package ig

import (
	"github.com/twenty-III/gort/internal/geom"
	"github.com/twenty-III/gort/internal/rgb"
	"github.com/twenty-III/gort/internal/world"
)

type Normals struct{}

func (Normals) Li(r geom.Ray, w *world.World) rgb.Color {
	hit, _, ok := w.Intersect(r, hitRange)
	if !ok {
		return rgb.Black
	}

	n := hit.Normal
	return rgb.RGB(n.X+1, n.Y+1, n.Z+1).Scale(0.5)
}
