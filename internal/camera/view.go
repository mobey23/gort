package camera

import (
	"github.com/twenty-III/gort/internal/geom"
)

type View struct {
	pixel00 geom.Point3
	pixelDx geom.Vec3
	pixelDy geom.Vec3
	origin  func() geom.Point3
}

func (v *View) Ray(ox, oy float64) geom.Ray {
	loc := v.pixel00.Move(v.pixelDx.Scale(ox).Add(v.pixelDy.Scale(oy)))
	og := v.origin()
	return geom.Ry(og, loc.Sub(og))
}
