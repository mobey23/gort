package geom

import "math"

var (
	FwdIv   = Interval{0, math.Inf(1)}
	EmptyIv = Interval{math.Inf(1), math.Inf(-1)}
)

type Interval struct {
	Mn, Mx float64
}

func Iv(mn, mx float64) Interval {
	if mn > mx {
		return EmptyIv
	}

	return Interval{mn, mx}
}

func (i Interval) Contains(x float64) bool {
	return i.Mn <= x && x <= i.Mx
}

func (i Interval) Surrounds(x float64) bool {
	return i.Mn < x && x < i.Mx
}

func (i Interval) Size() float64 {
	return max(0, i.Mx-i.Mn)
}

func (i Interval) Intersect(i2 Interval) Interval {
	return Iv(max(i.Mn, i2.Mn), min(i.Mx, i2.Mx))
}
