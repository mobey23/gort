package scene

import (
	"github.com/twenty-III/gort/internal/bg"
	"github.com/twenty-III/gort/internal/camera"
	"github.com/twenty-III/gort/internal/geom"
	"github.com/twenty-III/gort/internal/mat"
	"github.com/twenty-III/gort/internal/rgb"
	"github.com/twenty-III/gort/internal/shape"
	"github.com/twenty-III/gort/internal/world"
)

func ogWorld() Scene {
	objs := []world.Object{
		world.Obj(shape.NewSphere(geom.P3(0, -1000, 0), 1000), mat.NewLambertian(rgb.RGB(0.5, 0.5, 0.5))), // ground
	}

	for a := -15.0; a <= 15.0; a++ {
		for b := -15.0; b <= 15.0; b++ {
			chooseMat := geom.RandFloat64()
			center := geom.P3(a+geom.RandFloat64Range(-0.3, 0.3), 0.2, b+geom.RandFloat64Range(-0.3, 0.3))

			if center.Sub(geom.P3(0, 1, 0)).Len() > 1 && center.Sub(geom.P3(-4, 1, 0)).Len() > 1 && center.Sub(geom.P3(-8, 1, 0)).Len() > 1 {
				if chooseMat < 0.8 {
					albedo := rgb.Random().Mul(rgb.Random())
					objs = append(objs, world.Obj(shape.NewSphere(center, 0.2), mat.NewLambertian(albedo)))
				} else if chooseMat < 0.95 {
					albedo := rgb.RandomRange(0.5, 1)
					fuzz := geom.RandFloat64Range(0, 0.5)
					objs = append(objs, world.Obj(shape.NewSphere(center, 0.2), mat.NewMetal(fuzz, albedo)))
				} else {
					objs = append(objs, world.Obj(shape.NewSphere(center, 0.2), mat.NewDielectric(1.5)))
				}
			}
		}
	}

	objs = append(objs, world.Obj(shape.NewSphere(geom.P3(0, 1, 0), 1), mat.NewDielectric(1.5)))
	objs = append(objs, world.Obj(shape.NewSphere(geom.P3(-4, 1, 0), 1), mat.NewDielectric(0.5)))
	objs = append(objs, world.Obj(shape.NewSphere(geom.P3(-8, 1, 0), 1), mat.NewMetal(0.1, rgb.Lime)))

	return Scene{
		World: world.New(
			world.WithObjects(objs),
			world.WithBackground(bg.Gradient(rgb.LightGray, rgb.Red)),
		),

		Camera: camera.New(
			geom.P3(10, 3, 4),
			geom.P3(0, 1, 0),
			camera.WithVFov(25),
			camera.WithDefocusAngle(2.5),
		),
	}
}
