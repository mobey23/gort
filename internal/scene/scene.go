package scene

import (
	"fmt"

	"github.com/twenty-III/gort/internal/camera"
	"github.com/twenty-III/gort/internal/world"
)

type Scene struct {
	World  *world.World
	Camera *camera.Camera
}

var registry = map[string]func() Scene{
	"og-world": ogWorld,
	"bubbly":   bubbly,
	"sunset":   sunset,
	"snow":     snow,
	"pastel":   pastel,
}

func Build(name string) (Scene, error) {
	build, ok := registry[name]
	if !ok {
		return Scene{}, fmt.Errorf("unknown scene %q", name)
	}
	return build(), nil
}
