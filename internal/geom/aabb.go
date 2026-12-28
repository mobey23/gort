package geom

type AABB struct {
	xIv Interval
	yIv Interval
	zIv Interval
}

func (a AABB) Hit(r Ray, rayIv Interval) bool {
	i1 := intersect(r.O.X, r.Dir.X, a.xIv)
	i2 := intersect(r.O.Y, r.Dir.Y, a.yIv)
	i3 := intersect(r.O.Z, r.Dir.Z, a.zIv)

	return i1.Intersect(i2).Intersect(i3).Intersect(rayIv) != EmptyIv
}

func intersect(st, dir float64, iv Interval) Interval {
	tMn := (iv.Mn - st) / dir
	tMx := (iv.Mx - st) / dir
	return Iv(tMn, tMx)
}
