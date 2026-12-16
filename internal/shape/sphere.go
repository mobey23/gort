package shape

import (
	"math"

	"github.com/twenty-III/gort/internal/geom"
)

type Sphere struct {
	Center geom.Point3
	Radius float64
}

func NewSphere(center geom.Point3, radius float64) Sphere {
	return Sphere{
		Center: center,
		Radius: radius,
	}
}

func (s Sphere) Hit(r geom.Ray, rayInterval geom.Interval) (Hit, bool) {
	oc := s.Center.Sub(r.O)

	a := r.Dir.LenSq()
	h := r.Dir.Dot(oc)
	c := oc.LenSq() - s.Radius*s.Radius

	disc := h*h - a*c
	if disc < 0 {
		return Hit{}, false
	}

	sqrtD := math.Sqrt(disc)
	root1 := (h - sqrtD) / a
	root2 := (h + sqrtD) / a

	if rayInterval.Surrounds(root1) {
		return s.hitResults(r, root1), true
	}

	if rayInterval.Surrounds(root2) {
		return s.hitResults(r, root2), true
	}

	return Hit{}, false
}

func (s Sphere) hitResults(r geom.Ray, t float64) Hit {
	normal := r.At(t).Sub(s.Center).Scale(1 / s.Radius)
	return NewHit(r, t, normal)
}
