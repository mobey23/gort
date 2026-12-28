package scene

import (
	"math"
	"math/rand/v2"

	"github.com/twenty-III/gort/internal/camera"
	"github.com/twenty-III/gort/internal/geom"
	"github.com/twenty-III/gort/internal/mat"
	"github.com/twenty-III/gort/internal/rgb"
	"github.com/twenty-III/gort/internal/shape"
	"github.com/twenty-III/gort/internal/world"
)

const tmpGroundRadius = 1000.0

func sunset() Scene {
	ground := shape.NewSphere(geom.P3(0, -tmpGroundRadius, 0), tmpGroundRadius)

	glass := onGround(0, 0, 1)
	copper := onGround(-2.15, -0.7, 0.85)
	teal := onGround(2.1, -0.5, 0.8)

	objs := []world.Object{
		world.Obj(ground, mat.NewMetal(0.12, rgb.DuskPurple.Scale(0.8))),

		world.Obj(glass, mat.NewDielectric(1.5)),
		world.Obj(shape.NewSphere(glass.Center, 0.9), mat.NewDielectric(1/1.5)),
		world.Obj(shape.NewSphere(glass.Center, 0.5), mat.NewMetal(0.05, rgb.GoldMetal)),

		world.Obj(copper, mat.NewMetal(0.03, rgb.CopperMetal)),

		world.Obj(teal, mat.NewDielectric(1.5)),
		world.Obj(shape.NewSphere(teal.Center, 0.77), mat.NewLambertian(rgb.PeacockBlue)),
	}

	objs = append(objs, marbles([]shape.Sphere{glass, copper, teal})...)

	return Scene{
		World: world.New(
			world.WithObjects(objs),
			world.WithBackground(sunsetS(geom.V3(-0.42, 0.13, -1).Unit())),
		),

		Camera: camera.New(
			geom.P3(1.6, 1.25, 9),
			geom.P3(0, 0.8, 0.6),
			camera.WithVFov(24),
			camera.WithDefocusAngle(0.9),
		),
	}
}

func onGround(x, z, radius float64) shape.Sphere {
	d := tmpGroundRadius + radius
	y := math.Sqrt(d*d-x*x-z*z) - tmpGroundRadius
	return shape.NewSphere(geom.P3(x, y, z), radius)
}

func marbles(placed []shape.Sphere) []world.Object {
	rng := rand.New(rand.NewPCG(7, 23))
	between := func(a, b float64) float64 { return a + (b-a)*rng.Float64() }

	colors := []rgb.Color{
		rgb.Turquoise, rgb.Cerulean, rgb.Coral, rgb.Amber,
		rgb.Raspberry, rgb.Amethyst, rgb.Cream,
	}
	metals := []rgb.Color{rgb.GoldMetal, rgb.CopperMetal, rgb.SilverMetal}

	var objs []world.Object
	for range 260 {
		s := onGround(between(-6.5, 6.5), between(-8, 4), between(0.1, 0.24))
		if overlaps(s, placed) {
			continue
		}
		placed = append(placed, s)

		var m mat.Material
		switch p := rng.Float64(); {
		case p < 0.6:
			c := colors[rng.IntN(len(colors))]
			m = mat.NewLambertian(c.Mul(c)) // squared to undo the film's gamma
		case p < 0.82:
			m = mat.NewMetal(between(0, 0.2), metals[rng.IntN(len(metals))])
		default:
			m = mat.NewDielectric(1.5)
		}
		objs = append(objs, world.Obj(s, m))
	}
	return objs
}

func overlaps(s shape.Sphere, others []shape.Sphere) bool {
	const gap = 0.05
	for _, o := range others {
		if s.Center.Sub(o.Center).Len() < s.Radius+o.Radius+gap {
			return true
		}
	}
	return false
}

func sunsetS(sunDir geom.Vec3) world.BackgroundFunc {
	horizon := rgb.RGB(2.6, 0.95, 0.35)
	middle := rgb.RGB(1.1, 0.3, 0.42)
	zenith := rgb.RGB(0.13, 0.15, 0.5)
	halo := rgb.RGB(2.2, 0.9, 0.3)
	sun := rgb.RGB(28, 17, 8)

	return func(r geom.Ray) rgb.Color {
		dir := r.Dir.Unit()
		h := math.Sqrt(geom.Clamp01(dir.Y))

		var sky rgb.Color
		if h < 0.45 {
			sky = horizon.Lerp(middle, h/0.45)
		} else {
			sky = middle.Lerp(zenith, (h-0.45)/0.55)
		}

		c := max(0, dir.Dot(sunDir))
		return sky.
			Add(halo.Scale(math.Pow(c, 24))).
			Add(sun.Scale(math.Pow(c, 1500)))
	}
}
