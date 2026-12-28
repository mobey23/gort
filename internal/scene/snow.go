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

var snowWhite = mat.NewLambertian(rgb.RGB(0.86, 0.89, 0.94))

func ground() shape.Sphere {
	return shape.NewSphere(geom.P3(0, -tmpGroundRadius, 0), tmpGroundRadius)
}

func snow() Scene {
	objs := []world.Object{
		world.Obj(ground(), snowWhite),

		world.Obj(shape.NewSphere(geom.P3(-7, -11.2, -9), 12), snowWhite),
		world.Obj(shape.NewSphere(geom.P3(8, -13, -12), 14.2), snowWhite),
		world.Obj(shape.NewSphere(geom.P3(3.2, -3.75, 1.2), 4), snowWhite),

		world.Obj(onGround(-1.55, 1.7, 0.3), mat.NewMetal(0.05, rgb.RGB(0.8, 0.05, 0.08))),
		world.Obj(onGround(-0.85, 2.3, 0.2), mat.NewMetal(0.08, rgb.GoldMetal)),
		world.Obj(onGround(1.25, 2.1, 0.26), mat.NewDielectric(1.5)),
	}

	objs = append(objs, snowman(geom.P3(0, 0, 0))...)

	objs = append(objs, pine(geom.P3(-2.7, 0, -1.8), 1)...)
	objs = append(objs, pine(geom.P3(2.6, 0, -2.2), 1.15)...)
	objs = append(objs, pine(geom.P3(-5.2, 0.4, -5.5), 1.4)...)
	objs = append(objs, pine(geom.P3(5.6, 0.4, -6), 1.3)...)
	objs = append(objs, pine(geom.P3(0.9, 0, -7), 1.2)...)

	rng := rand.New(rand.NewPCG(12, 25))
	between := func(a, b float64) float64 { return a + (b-a)*rng.Float64() }
	for range 130 {
		flake := geom.P3(between(-5, 5), between(0.3, 5), between(-5, 4))
		objs = append(objs, world.Obj(shape.NewSphere(flake, between(0.02, 0.045)), snowWhite))
	}

	return Scene{
		World: world.New(
			world.WithObjects(objs),
			world.WithBackground(winterSky(geom.V3(-0.8, 0.45, 0.35).Unit())),
		),

		Camera: camera.New(
			geom.P3(-1.3, 1.1, 9),
			geom.P3(0, 1.25, 0.4),
			camera.WithVFov(27),
			camera.WithDefocusAngle(0.7),
		),
	}
}

func snowman(base geom.Point3) []world.Object {
	coal := mat.NewLambertian(rgb.RGB(0.02, 0.02, 0.025))
	carrot := mat.NewLambertian(rgb.RGB(0.95, 0.28, 0.03))
	scarf := mat.NewLambertian(rgb.RGB(0.7, 0.03, 0.06))

	at := func(x, y, z, r float64, m mat.Material) world.Object {
		return world.Obj(shape.NewSphere(base.Move(geom.V3(x, y, z)), r), m)
	}

	objs := []world.Object{
		at(0, 0.6, 0, 0.72, snowWhite),
		at(0, 1.5, 0, 0.52, snowWhite),
		at(0, 2.2, 0, 0.38, snowWhite),

		at(-0.13, 2.3, 0.345, 0.045, coal),
		at(0.13, 2.3, 0.345, 0.045, coal),

		at(0, 1.66, 0.5, 0.045, coal),
		at(0, 1.48, 0.525, 0.045, coal),
		at(0, 1.3, 0.485, 0.045, coal),
	}

	for i := -2.0; i <= 2; i++ {
		x := i * 0.065
		y := -0.15 + 0.012*i*i
		z := math.Sqrt(0.38*0.38 - x*x - y*y)
		objs = append(objs, at(x, 2.2+y, z, 0.022, coal))
	}

	for i := range 9 {
		t := float64(i) / 8
		objs = append(objs, at(0, 2.2-0.03*t, 0.37+0.3*t, 0.06-0.045*t, carrot))
	}

	const beads = 22
	for i := range beads {
		sin, cos := math.Sincos(2 * math.Pi * float64(i) / beads)
		objs = append(objs, at(0.31*cos, 1.9, 0.31*sin, 0.095, scarf))
	}
	for i := range 5 {
		t := float64(i)
		objs = append(objs, at(0.2+0.015*t, 1.84-0.1*t, 0.38+0.045*t, 0.085, scarf))
	}

	return objs
}

func pine(base geom.Point3, scale float64) []world.Object {
	needles := mat.NewLambertian(rgb.RGB(0.03, 0.16, 0.1))

	var objs []world.Object
	y := 0.45
	for _, r := range []float64{0.8, 0.66, 0.52, 0.38, 0.24} {
		center := base.Move(geom.V3(0, y*scale, 0))
		capCenter := center.Move(geom.V3(0, 0.3*r*scale, 0))
		objs = append(objs,
			world.Obj(shape.NewSphere(center, r*scale), needles),
			world.Obj(shape.NewSphere(capCenter, 0.9*r*scale), snowWhite),
		)
		y += r * 0.95
	}
	return objs
}

func winterSky(sunDir geom.Vec3) world.BackgroundFunc {
	horizon := rgb.RGB(2.6, 1.25, 1.1)
	zenith := rgb.RGB(0.12, 0.6, 2.4)
	sun := rgb.RGB(16, 11, 7)

	return func(r geom.Ray) rgb.Color {
		dir := r.Dir.Unit()
		h := math.Sqrt(geom.Clamp01(dir.Y))
		c := max(0, dir.Dot(sunDir))
		return horizon.Lerp(zenith, geom.Clamp01(1.5*h)).Add(sun.Scale(math.Pow(c, 60)))
	}
}
