package render

import (
	"github.com/twenty-III/gort/internal/ig"
	"github.com/twenty-III/gort/internal/sm"
)

type Option func(*Render)

func WithTileSize(s int) Option {
	return func(r *Render) {
		r.tileSize = s
	}
}

func WithWorkers(w int) Option {
	return func(r *Render) {
		r.workers = w
	}
}

func WithSampler(sp sm.Sampler) Option {
	return func(r *Render) {
		r.sp = sp
	}
}

func WithIntegrator(in ig.Integrator) Option {
	return func(r *Render) {
		r.in = in
	}
}
