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

func bubbly() Scene {
	var objs = []world.Object{
		world.Obj(shape.NewSphere(geom.P3(0, 0.5, -1), 0.5), mat.NewDielectric(1.5)),
		world.Obj(shape.NewSphere(geom.P3(0, 0.5, -1), 0.4), mat.NewDielectric(1/1.5)),
		world.Obj(shape.NewSphere(geom.P3(0, 0.5, -1), 0.3), mat.NewLambertian(rgb.Gold)),

		world.Obj(shape.NewSphere(geom.P3(0.7, 0.2, -0.8), 0.2), mat.NewLambertian(rgb.Lime)),
		world.Obj(shape.NewSphere(geom.P3(-0.7, 0.2, -0.8), 0.2), mat.NewLambertian(rgb.Coral)),

		world.Obj(shape.NewSphere(geom.P3(0, -1000, -1), 1000), mat.NewDielectric(1.2)),
		world.Obj(shape.NewSphere(geom.P3(0, -1000, -1), 999), mat.NewMetal(0.2, rgb.Brown)),
	}

	return Scene{
		World: world.New(
			world.WithObjects(objs),
			world.WithBackground(bg.Gradient(rgb.LightGray, rgb.Red)),
		),

		Camera: camera.New(
			geom.P3(-2, 0.5, 1.5),
			geom.P3(0, 0.5, -1),
			camera.WithVFov(25),
			camera.WithDefocusAngle(2.5),
		),
	}
}
