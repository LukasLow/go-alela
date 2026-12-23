//go:build alela

package routes

import (
	"fmt"
	"net/http"
)

func Load(r *http.Request) (map[string]any, error) {
	id, err := requestedWorld(r)
	if err != nil {
		return nil, fmt.Errorf("ungültige Welt-Nummer")
	}
	world := worldByID(id, true)
	if world == nil {
		return nil, fmt.Errorf("Welt-Limit erreicht")
	}
	return map[string]any{"worldID": id, "biome": [...]string{"Smaragdwiese", "Goldwüste", "Frosttundra", "Vulkankrater"}[world.biome], "instance": world.tag}, nil
}
