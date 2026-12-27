package ig

import (
	"math"

	"github.com/twenty-III/gort/internal/geom"
	"github.com/twenty-III/gort/internal/rgb"
	"github.com/twenty-III/gort/internal/world"
)

var hitRange = geom.Iv(0.000001, math.Inf(1))

type Integrator interface {
	Li(r geom.Ray, w *world.World) rgb.Color
}
