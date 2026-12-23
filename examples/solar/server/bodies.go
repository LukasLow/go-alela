package solarserver

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"net/http"
)

type solarMoon struct {
	Name                              string
	Orbit, Radius, Speed, Phase, Tilt float64
	Color                             [3]uint8
}

type solarBody struct {
	Slug, Name, Kind, Tagline, Description string
	AU, Gravity, Period                    float64
	Moons                                  []solarMoon
}

func solarBodyFor(r *http.Request) (solarBody, error) {
	body, ok := solarBodies[r.PathValue("slug")]
	if !ok {
		return solarBody{}, fs.ErrNotExist
	}
	return body, nil
}
func (b solarBody) SceneMoons() string {
	data, _ := json.Marshal(b.Moons)
	return string(data)
}
func (b solarBody) Distance() string {
	if b.AU == 0 {
		return "Zentrum (0 AE)"
	}
	return fmt.Sprintf("%.2f AE · %.1f Lichtminuten", b.AU, b.AU*8.317)
}
func (b solarBody) GravityLabel() string { return fmt.Sprintf("%.2f m/s²", b.Gravity) }
func (b solarBody) PeriodLabel() string {
	if b.Period == 0 {
		return "~25 Tage (Rotation)"
	}
	return fmt.Sprintf("%.0f Erdtage", b.Period)
}
func (b solarBody) Weight(mass int) string {
	return fmt.Sprintf("%.1f kg", float64(mass)*b.Gravity/9.81)
}

var solarBodies = map[string]solarBody{
	"sonne":   {"sonne", "Sonne", "Gelber Zwergstern (G2V)", "99,86 % der gesamten Masse unseres Sonnensystems", "Ein gigantischer Plasma-Reaktor aus Wasserstoff und Helium. Ihr Magnetfeld treibt Sonnenwinde bis weit hinter Neptun an.", 0.0, 274.0, 0.0, nil},
	"merkur":  {"merkur", "Merkur", "Gesteinsplanet", "Der sonnennächste und schnellste Planet", "Von Einschlagkratern übersät und ohne nennenswerte Atmosphäre schwanken die Temperaturen zwischen −180 °C und +430 °C.", 0.39, 3.70, 88.0, nil},
	"venus":   {"venus", "Venus", "Gesteinsplanet", "Dichte Schwefelsäure-Wolken und extremer Treibhauseffekt", "Fast so groß wie die Erde, aber mit über 460 °C Oberflächentemperatur und rückläufiger Eigenrotation.", 0.72, 8.87, 224.7, nil},
	"erde":    {"erde", "Erde", "Gesteinsplanet", "Flüssige Ozeane, Sauerstoff-Atmosphäre und ein großer Mond", "Der einzige bekannte Planet mit Leben. Ein starkes Magnetfeld schützt Atmosphäre und Kontinente vor dem Sonnenwind.", 1.00, 9.81, 365.25, []solarMoon{{"Mond", 3.25, 0.44, 0.72, 0.6, 0.14, [3]uint8{196, 198, 204}}}},
	"mars":    {"mars", "Mars", "Gesteinsplanet", "Der rote Planet mit Olympus Mons und polaren Eiskappen", "Eisenoxid-Staub färbt seine Wüsten rostrot. Zwei kleine, unregelmäßige Monde — Phobos und Deimos — umkreisen ihn.", 1.52, 3.72, 687.0, []solarMoon{{"Phobos", 2.65, 0.22, 1.45, 0.4, 0.08, [3]uint8{168, 154, 144}}, {"Deimos", 3.65, 0.16, 0.78, 2.7, -0.10, [3]uint8{184, 172, 160}}}},
	"jupiter": {"jupiter", "Jupiter", "Gasriese", "Der größte Planet mit dem Großen Roten Fleck und 4 Galileischen Monden", "Schnelle Stürme ziehen bunte Wolkenbänder um den Gasriesen. Io, Europa, Ganymed und Kallisto bilden ein eigenes Mini-System.", 5.20, 24.79, 4332.6, []solarMoon{{"Io", 2.75, 0.22, 1.55, 0.2, 0.04, [3]uint8{242, 212, 92}}, {"Europa", 3.35, 0.20, 1.12, 1.9, -0.05, [3]uint8{224, 216, 206}}, {"Ganymed", 4.05, 0.28, 0.78, 3.6, 0.07, [3]uint8{178, 168, 154}}, {"Kallisto", 4.75, 0.25, 0.52, 5.1, -0.06, [3]uint8{136, 128, 122}}}},
	"saturn":  {"saturn", "Saturn", "Ring-Gasriese", "Spektakuläres Eiskristall-Ringsystem mit Cassini-Teilung", "Seine tausenden Ringe aus Wassereis spannen sich über 280.000 km und werden von über 140 Monden — allen voran Titan — begleitet.", 9.58, 10.44, 10759.2, []solarMoon{{"Enceladus", 4.15, 0.18, 1.18, 0.9, 0.36, [3]uint8{238, 246, 255}}, {"Titan", 4.95, 0.30, 0.62, 3.2, 0.40, [3]uint8{236, 184, 96}}}},
	"uranus":  {"uranus", "Uranus", "Eisriese", "Türkisblaue Methan-Atmosphäre und stark gekippte Rotationsachse", "Uranus rollt fast auf der Seite um die Sonne und besitzt ein feines, steil geneigtes Ringsystem.", 19.20, 8.69, 30688.5, []solarMoon{{"Titania", 3.45, 0.22, 0.92, 1.1, 0.95, [3]uint8{196, 206, 212}}, {"Oberon", 4.20, 0.21, 0.64, 4.1, 0.95, [3]uint8{172, 178, 188}}}},
	"neptun":  {"neptun", "Neptun", "Eisriese", "Tiefblaues Sturm-System mit Überschallwinden über 2.000 km/h", "Der äußerste Planet des Sonnensystems. Sein großer Mond Triton umkreist ihn rückläufig.", 30.05, 11.15, 60182.0, []solarMoon{{"Triton", 3.50, 0.26, -0.82, 2.1, -0.35, [3]uint8{218, 206, 202}}}},
}
