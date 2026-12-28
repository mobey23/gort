package scene

import (
	"math"

	"github.com/twenty-III/gort/internal/camera"
	"github.com/twenty-III/gort/internal/geom"
	"github.com/twenty-III/gort/internal/mat"
	"github.com/twenty-III/gort/internal/rgb"
	"github.com/twenty-III/gort/internal/shape"
	"github.com/twenty-III/gort/internal/world"
)

func pastel() Scene {
	colors := []rgb.Color{
		rgb.PastelPink, rgb.PastelBlue, rgb.PastelYellow, rgb.PastelGreen,
		rgb.PastelPurple, rgb.PastelOrange, rgb.PastelRed,
	}

	objs := []world.Object{
		world.Obj(ground(), mat.NewLambertian(rgb.RGB(0.85, 0.62, 0.62))),
		world.Obj(onGround(-2.6, 1.1, 0.42), mat.NewMetal(0.03, rgb.GoldMetal)),
		world.Obj(onGround(2.45, 1.3, 0.36), mat.NewDielectric(1.5)),
	}

	const (
		r     = 0.5
		size  = 4
		layer = r * math.Sqrt2
	)
	n := 0
	for level := range size {
		side := size - level
		offset := float64(side-1) * r
		for i := range side {
			for j := range side {
				center := geom.P3(
					2*r*float64(i)-offset,
					r+layer*float64(level),
					2*r*float64(j)-offset,
				)
				if level == size-1 {
					objs = append(objs, world.Obj(shape.NewSphere(center, r), mat.NewMetal(0.03, rgb.GoldMetal)))
					continue
				}

				c := colors[n%len(colors)]
				n++
				objs = append(objs,
					world.Obj(shape.NewSphere(center, r), mat.NewDielectric(1.4)),
					world.Obj(shape.NewSphere(center, 0.97*r), mat.NewLambertian(c.Mul(c))),
				)
			}
		}
	}

	return Scene{
		World: world.New(
			world.WithObjects(objs),
			world.WithBackground(studio(geom.V3(-0.6, 0.7, 0.5).Unit())),
		),

		Camera: camera.New(
			geom.P3(3.6, 2.6, 8.6),
			geom.P3(0, 1.15, 0),
			camera.WithVFov(28),
			camera.WithDefocusAngle(0.4),
		),
	}
}

func studio(lightDir geom.Vec3) world.BackgroundFunc {
	bottom := rgb.RGB(2, 1.15, 1.2)
	top := rgb.RGB(1, 1, 2)
	light := rgb.RGB(12, 11, 10)

	return func(r geom.Ray) rgb.Color {
		dir := r.Dir.Unit()
		c := max(0, dir.Dot(lightDir))
		return bottom.Lerp(top, math.Sqrt(geom.Clamp01(dir.Y))).
			Add(light.Scale(math.Pow(c, 50)))
	}
}
