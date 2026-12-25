package main

import (
	"fmt"
	"os"

	"github.com/twenty-III/gort/internal/film"
	"github.com/twenty-III/gort/internal/render"
	"github.com/twenty-III/gort/internal/scene"
)

const (
	imageWidth  = 800
	imageHeight = 450
	imagePath   = "out/image.png"
)

func main() {
	scn, err := scene.Build("bubbly")
	handle(err, "error in building scene")

	f := render.New(
		render.WithSize(imageWidth, imageHeight),
		render.WithSampleGrid(10),
		render.WithMaxDepth(10),
	).Render(scn.World, scn.Camera)

	handle(film.SavePNG(imagePath, f.Develop(film.Reinhard)), "error in saving image")
}

func handle(err error, msg string) {
	if err != nil {
		fmt.Fprintf(os.Stderr, "%v: %v\n", msg, err)
		os.Exit(1)
	}
}
