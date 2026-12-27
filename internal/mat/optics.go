package mat

import (
	"math"

	"github.com/twenty-III/gort/internal/geom"
)

func reflect(dir, normal geom.Vec3) geom.Vec3 {
	return dir.Sub(normal.Scale(2 * normal.Dot(dir)))
}

func refract(unitDir, normal geom.Vec3, eta float64) (geom.Vec3, bool) {
	cosIn := cosIncident(unitDir, normal)
	sinIn := math.Sqrt(1 - cosIn*cosIn)
	if eta*sinIn >= 1 {
		return geom.Vec3{}, false
	}

	perp := unitDir.Add(normal.Scale(cosIn)).Scale(eta)
	parallel := normal.Scale(-math.Sqrt(max(0, 1-perp.LenSq())))
	return perp.Add(parallel), true
}

func reflectance(cosIn, eta float64) float64 {
	r0 := math.Pow((1-eta)/(1+eta), 2)
	return r0 + (1-r0)*math.Pow(1-cosIn, 5)
}

func cosIncident(unitDir, normal geom.Vec3) float64 {
	return min(-unitDir.Dot(normal), 1)
}
