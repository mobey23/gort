package main

import (
	"fmt"
	"os"

	"github.com/twenty-III/gort/internal/bg"
	"github.com/twenty-III/gort/internal/camera"
	"github.com/twenty-III/gort/internal/geom"
	"github.com/twenty-III/gort/internal/mat"
	"github.com/twenty-III/gort/internal/render"
	"github.com/twenty-III/gort/internal/rgb"
	"github.com/twenty-III/gort/internal/shape"
	"github.com/twenty-III/gort/internal/world"
)

const (
	imageWidth  = 1920
	imageHeight = 1080
	imagePath   = "out/image.png"
)

// var sceneObjects = []world.Object{
// 	world.Obj(shape.NewSphere(geom.P3(0, 0, -1), 0.5), mat.NewDielectric(1.5)),
// 	world.Obj(shape.NewSphere(geom.P3(0, 0, -1), 0.4), mat.NewDielectric(1/1.5)),
// 	world.Obj(shape.NewSphere(geom.P3(0, 0, -1), 0.39), mat.NewMetal(0.1, rgb.Gold)),

// 	world.Obj(shape.NewSphere(geom.P3(0.7, -0.3, -0.8), 0.2), mat.NewLambertian(rgb.Lime)),
// 	world.Obj(shape.NewSphere(geom.P3(-0.7, -0.3, -0.8), 0.2), mat.NewLambertian(rgb.Coral)),

// 	world.Obj(shape.NewSphere(geom.P3(0, -100.5, -1), 100), mat.NewDielectric(1.2)),
// 	world.Obj(shape.NewSphere(geom.P3(0, -100.5, -1), 98), mat.NewMetal(0.2, rgb.Brown)),
// }

func main() {
	// scene := world.New(
	// 	world.WithObjects(sceneObjects),
	// 	world.WithBackground(bg.Gradient(rgb.LightGray, rgb.Red)),
	// )

	cam := camera.New(
		geom.P3(10, 3, 4),
		geom.P3(0, 1, 0),
		camera.WithVFov(25),
	)

	renderer := render.New(
		render.WithSize(imageWidth, imageHeight),
		render.WithSampleGrid(25),
		render.WithMaxDepth(50),
	)

	img := renderer.Render(OgWorld(), cam)

	if err := img.Save(imagePath); err != nil {
		fmt.Fprintf(os.Stderr, "error saving image: %v\n", err)
		os.Exit(1)
	}
}

func OgWorld() *world.World {
	objs := []world.Object{
		world.Obj(shape.NewSphere(geom.P3(0, -1000, 0), 1000), mat.NewLambertian(rgb.RGB(0.5, 0.5, 0.5))), // ground
	}

	for a := -15.0; a < 5.0; a += 0.8 {
		for b := -6.0; b < 5.0; b += 0.5 {
			chooseMat := geom.RandFloat64()
			center := geom.P3(a*0.9*geom.RandFloat64(), 0.2, b*0.9*geom.RandFloat64())

			if center.Sub(geom.P3(4, 1, 0)).Len() > 1.7 && center.Sub(geom.P3(0, 1, 0)).Len() > 1.5 && center.Sub(geom.P3(-4, 1, 0)).Len() > 1.3 {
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
	objs = append(objs, world.Obj(shape.NewSphere(geom.P3(-4, 1, 0), 1), mat.NewLambertian(rgb.Teal)))
	objs = append(objs, world.Obj(shape.NewSphere(geom.P3(-8, 1, 0), 1), mat.NewMetal(0, rgb.Coral)))

	return world.New(
		world.WithObjects(objs),
		world.WithBackground(bg.Gradient(rgb.LightGray, rgb.Red)),
	)
}
