package shape

import "github.com/twenty-III/gort/internal/geom"

type AABB struct {
	minPt geom.Point3
	maxPt geom.Point3
}
