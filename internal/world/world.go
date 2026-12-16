package world

import (
	"github.com/twenty-III/gort/internal/geom"
	"github.com/twenty-III/gort/internal/mat"
	"github.com/twenty-III/gort/internal/rgb"
	"github.com/twenty-III/gort/internal/shape"
)

type BackgroundFunc func(r geom.Ray) rgb.Color

type Object struct {
	Shape    shape.Shape
	Material mat.Material
}

func Obj(s shape.Shape, m mat.Material) Object {
	return Object{s, m}
}

type World struct {
	objects    []Object
	background BackgroundFunc
}

func New(opts ...Option) *World {
	w := &World{
		objects: []Object{},
		background: func(geom.Ray) rgb.Color {
			return rgb.Black
		},
	}

	w.Update(opts...)

	return w
}

func (w *World) Update(opts ...Option) {
	for _, opt := range opts {
		opt(w)
	}
}

func (w *World) Intersect(r geom.Ray, rayIv geom.Interval) (shape.Hit, mat.Material, bool) {
	isHitting := false
	var closestHit shape.Hit
	var closestMat mat.Material

	for _, obj := range w.objects {
		if hit, ok := obj.Shape.Hit(r, rayIv); ok {
			isHitting = true
			closestHit = hit
			closestMat = obj.Material
			rayIv.Mx = hit.T
		}
	}

	if !isHitting {
		return shape.Hit{}, nil, false
	}

	return closestHit, closestMat, true
}

func (w *World) Background(r geom.Ray) rgb.Color {
	return w.background(r)
}
