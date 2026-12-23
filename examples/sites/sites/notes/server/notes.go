package routes

import (
	"net"
	"net/http"
)

type Note struct{ Slug, Title, Category, Date, Summary, Text string }

var notes = []Note{
	{"nebel", "Ein Morgen im Nebel", "Wald", "14. Oktober", "Wenn die Konturen verschwinden, fallen die kleinen Dinge auf.", "Die ersten Tropfen hängen am Rand eines Farnblatts. Weiter oben hört man die Raben, aber selbst die nächste Fichte bleibt unsichtbar. Erst kurz vor neun zeichnet sich der Kamm wieder ab."},
	{"licht", "Das letzte Licht am Grat", "Berge", "28. September", "Ein kurzer Umweg vor dem Abstieg ins Tal.", "Auf der Westseite wärmt die Sonne noch die Steine. Die Wiese unter dem Gipfel liegt längst im Schatten. Ein Turmfalke hält sich im Wind über uns."},
	{"ufer", "Am stillen Ufer", "Wasser", "06. September", "Spuren im Sand und ein Eisvogel zwischen den Weiden.", "Im flachen Wasser stehen die Abdrücke eines Reihers. Wir warten am alten Steg, bis ein blauer Strich knapp über der Wasseroberfläche vorbeizieht."},
}

func lookup(slug string) *Note {
	for i := range notes {
		if notes[i].Slug == slug {
			return &notes[i]
		}
	}
	return nil
}
func studioURL(r *http.Request) string {
	if _, port, err := net.SplitHostPort(r.Host); err == nil {
		return "//studio.localhost:" + port + "/"
	}
	return "//studio.example/"
}
