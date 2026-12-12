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

var sceneObjects = []world.Object{
	world.NewObject(shape.NewSphere(geom.P3(0, 0, -1), 0.5), mat.NewDielectric(1.5)),
	world.NewObject(shape.NewSphere(geom.P3(0, 0, -1), 0.4), mat.NewDielectric(1/1.5)),
	world.NewObject(shape.NewSphere(geom.P3(0, 0, -1), 0.39), mat.NewMetal(0.1, rgb.Gold)),

	world.NewObject(shape.NewSphere(geom.P3(0.7, -0.3, -0.8), 0.2), mat.NewLambertian(rgb.Lime)),
	world.NewObject(shape.NewSphere(geom.P3(-0.7, -0.3, -0.8), 0.2), mat.NewLambertian(rgb.Coral)),

	world.NewObject(shape.NewSphere(geom.P3(0, -100.5, -1), 100), mat.NewDielectric(1.2)),
	world.NewObject(shape.NewSphere(geom.P3(0, -100.5, -1), 98), mat.NewMetal(0.2, rgb.Brown)),
}

func main() {
	scene := world.New(
		world.WithObjects(sceneObjects),
		world.WithBackground(bg.Gradient(rgb.LightGray, rgb.Red)),
	)

	cam := camera.New(
		geom.P3(-2.5, 0, 1.5),
		geom.P3(0, 0, -1),
		camera.WithVFov(25),
	)

	renderer := render.New(
		render.WithSize(imageWidth, imageHeight),
		render.WithSampleGrid(5),
		render.WithMaxDepth(10),
	)

	img := renderer.Render(scene, cam)

	if err := img.Save(imagePath); err != nil {
		fmt.Fprintf(os.Stderr, "error saving image: %v\n", err)
		os.Exit(1)
	}
}
