package main

import (
	"fmt"
	"os"

	"github.com/twenty-III/gort/internal/film"
	"github.com/twenty-III/gort/internal/ig"
	"github.com/twenty-III/gort/internal/render"
	"github.com/twenty-III/gort/internal/scene"
	"github.com/twenty-III/gort/internal/sm"
)

const (
	imageWidth  = 1920
	imageHeight = 1080
	imagePath   = "out/image.png"
)

func main() {
	scn, err := scene.Build("bubbly")
	handle(err, "error in building scene")

	sp := sm.NewStrat(10)
	in := ig.NewPathTracer(10)

	f := render.New(imageWidth, imageHeight,
		render.WithTileSize(64),
		render.WithSampler(sp),
		render.WithIntegrator(in),
	).Render(scn.World, scn.Camera)

	img := f.Develop(film.Reinhard)
	handle(film.SavePNG(imagePath, img), "error in saving image")
}

func handle(err error, msg string) {
	if err != nil {
		fmt.Fprintf(os.Stderr, "%v: %v\n", msg, err)
		os.Exit(1)
	}
}
