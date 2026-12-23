package galaxy

import (
	"fmt"
	"math"
)

type Region struct {
	Name    string
	LY      int
	Summary string
}

var Regions = [...]Region{
	{"Sagittarius A* (Galaktisches Zentrum)", 26670, "Supermassereiches Schwarzes Loch mit rund 4,3 Mio. Sonnenmassen im Herzen des zentralen Bulges."},
	{"Orion-Cygnus-Arm (Unsere Heimat)", 0, "Ein lokaler Spiralarm-Ausläufer mit etwa 3.500 Lichtjahren Breite — hier kreist unser Sonnensystem."},
	{"Perseus-Arm", 6400, "Einer der beiden großen Hauptspiralarme der Milchstraße, reich an jungen blauen OB-Überriesen."},
	{"Carinanebel (NGC 3372)", 8500, "Eine der größten H-II-Sternentstehungsregionen unserer Galaxie mit leuchtend rosa Emissionswolken."},
	{"Plejaden (M45)", 444, "Junger offener Sternhaufen aus heißen blauen Sternen, umgeben von feinem Reflexionsnebel."},
}

type Inspector struct {
	Index   int
	Parsecs bool
}

func (i *Inspector) Step(delta int) {
	i.Index = ((i.Index+delta)%len(Regions) + len(Regions)) % len(Regions)
}

func (i Inspector) Distance() string {
	region := Regions[i.Index]
	if region.LY == 0 {
		return "0 (Sonnensystem)"
	}
	if i.Parsecs {
		return fmt.Sprintf("%.0f Parsec", math.Round(float64(region.LY)/3.26156))
	}
	return fmt.Sprintf("%d Lichtjahre", region.LY)
}
