package render

import (
	"math"
	"math/rand/v2"
	"runtime"
	"sync"
	"sync/atomic"

	"github.com/twenty-III/gort/internal/camera"
	"github.com/twenty-III/gort/internal/film"
	"github.com/twenty-III/gort/internal/geom"
	"github.com/twenty-III/gort/internal/rgb"
	"github.com/twenty-III/gort/internal/world"
)

type Render struct {
	width      int
	height     int
	sampleGrid int
	maxDepth   int
	workers    int
}

func New(opts ...Option) *Render {
	r := &Render{
		width:      1920,
		height:     1080,
		sampleGrid: 1,
		maxDepth:   4,
		workers:    runtime.GOMAXPROCS(0),
	}

	r.Update(opts...)

	return r
}

func (r *Render) Update(opts ...Option) {
	for _, opt := range opts {
		opt(r)
	}
}

func (r *Render) Render(w *world.World, c *camera.Camera) *film.Film {
	f := film.New(r.width, r.height)
	vp := c.View(r.width, r.height)

	var nextRow atomic.Int64
	var wg sync.WaitGroup

	for range r.workers {
		wg.Go(func() {
			for {
				y := int(nextRow.Add(1) - 1)
				if y >= r.height {
					return
				}

				for x := range r.width {
					f.Set(x, y, samplePixel(x, y, r.sampleGrid, &vp, w, r.maxDepth))
				}
			}
		})
	}
	wg.Wait()

	return f
}

func rayColor(r geom.Ray, w *world.World, mDepth int) rgb.Color {
	att := rgb.White
	hitRange := geom.Iv(0.000001, math.Inf(1))

	for range mDepth {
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
	}

	return rgb.Black
}

func samplePixel(x, y, grid int, vp *camera.View, w *world.World, maxDepth int) rgb.Color {
	inv := 1 / float64(grid)
	sum := rgb.Black

	for sy := range grid {
		for sx := range grid {
			ox := float64(x) - 0.5 + (float64(sx)+rand.Float64())*inv
			oy := float64(y) - 0.5 + (float64(sy)+rand.Float64())*inv
			sum = sum.Add(rayColor(vp.Ray(ox, oy), w, maxDepth))
		}
	}

	return sum.Scale(inv * inv)
}
