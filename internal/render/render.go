package render

import (
	"image"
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
	width    int
	height   int
	tileSize int
	workers  int
	sp       sm.Sampler
	in       ig.Integrator
}

func New(width, height int, opts ...Option) *Render {
	r := &Render{
		width:    width,
		height:   height,
		tileSize: 32,
		workers:  runtime.GOMAXPROCS(0),
		sp:       sm.NewStrat(10),
		in:       ig.NewPathTracer(5),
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

	paint := func(sx, sy float64) rgb.Color {
		return r.in.Li(vp.Ray(sx, sy), w)
	}

	var wg sync.WaitGroup
	var next atomic.Int64
	ts := tiles(r.width, r.height, r.tileSize)

	for range r.workers {
		wg.Go(func() {
			for {
				i := int(next.Add(1) - 1)
				if i >= len(ts) {
					return
				}

				r.renderTile(ts[i], f, paint)
			}
		})
	}

	wg.Wait()

	return f
}

func (r *Render) renderTile(t image.Rectangle, f *film.Film, p sm.Painter) {
	for y := t.Min.Y; y < t.Max.Y; y++ {
		for x := t.Min.X; x < t.Max.X; x++ {
			f.Set(x, y, r.sp.Sm(x, y, p))
		}
	}
}

func tiles(width, height, size int) []image.Rectangle {
	full := image.Rect(0, 0, width, height)

	ts := make([]image.Rectangle, 0)
	for y := 0; y < height; y += size {
		for x := 0; x < width; x += size {
			ts = append(ts, image.Rect(x, y, x+size, y+size).Intersect(full))
		}
	}

	return ts
}
