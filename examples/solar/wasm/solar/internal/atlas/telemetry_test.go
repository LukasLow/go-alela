package atlas

import "testing"

func TestMissionTelemetryMatchesReference(t *testing.T) {
	for _, tt := range []struct {
		body string
		mass int
		want string
	}{
		{"saturn", 75, "272f900c283fe20c"},
		{"saturn", 85, "204573102f9d5808"},
		{"erde", 75, "ec9af353e44bfb55"},
	} {
		if got := Fingerprint(tt.body, tt.mass); got != tt.want {
			t.Fatalf("Fingerprint(%q, %d) = %s, want %s", tt.body, tt.mass, got, tt.want)
		}
	}
	if got := Weight(OrbitBodies[3].Gravity, 75); got != 75 {
		t.Fatalf("Earth weight = %v, want 75", got)
	}
}
