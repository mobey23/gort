package shape

import "github.com/twenty-III/gort/internal/geom"

type Hit struct {
	T         float64
	Point     geom.Point3
	Normal    geom.Vec3
	FrontFace bool
}

func NewHit(ray geom.Ray, t float64, normal geom.Vec3) Hit {
	pt := ray.At(t)
	frontFace := true
	if normal.Dot(ray.Dir) > 0 {
		frontFace = false
		normal = normal.Neg()
	}

	return Hit{
		T:         t,
		Point:     pt,
		Normal:    normal,
		FrontFace: frontFace,
	}
}

type Shape interface {
	Hit(r geom.Ray, rayInterval geom.Interval) (Hit, bool)
}
