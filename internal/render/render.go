package render

import (
	"runtime"
	"sync"
	"sync/atomic"

	"github.com/twenty-III/gort/internal/camera"
	"github.com/twenty-III/gort/internal/film"
	"github.com/twenty-III/gort/internal/ig"
	"github.com/twenty-III/gort/internal/rgb"
	"github.com/twenty-III/gort/internal/sm"
	"github.com/twenty-III/gort/internal/world"
)

type Render struct {
	width   int
	height  int
	workers int
	sp      sm.Sampler
	in      ig.Integrator
}

func New(width, height int, opts ...Option) *Render {
	r := &Render{
		width:   width,
		height:  height,
		workers: runtime.GOMAXPROCS(0),
		sp:      sm.NewStrat(10),
		in:      ig.NewPathTracer(5),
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
	vp := c.View(r.width, r.height)
	f := film.New(r.width, r.height)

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
					f.Set(x, y, r.sp.Sm(x, y, func(sx, sy float64) rgb.Color {
						ray := vp.Ray(sx, sy)
						return r.in.Li(ray, w)
					}))
				}
			}
		})
	}

	wg.Wait()

	return f
}
