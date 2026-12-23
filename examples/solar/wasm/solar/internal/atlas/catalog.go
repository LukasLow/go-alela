package atlas

// OrbitBody is the configuration shared by the orrery and close-up scenes.
type OrbitBody struct {
	Slug                                   string
	Orbit, Radius, Speed, Closeup, Gravity float64
	RingInner, RingOuter, RingTilt         float64
}

var OrbitBodies = [...]OrbitBody{
	{"sonne", 0.0, 1.55, 0.0, 2.15, 274.0, 0, 0, 0},
	{"merkur", 2.55, 0.24, 1.65, 1.65, 3.70, 0, 0, 0},
	{"venus", 3.45, 0.36, 1.18, 1.78, 8.87, 0, 0, 0},
	{"erde", 4.55, 0.40, 0.90, 1.82, 9.81, 0, 0, 0},
	{"mars", 5.70, 0.31, 0.68, 1.72, 3.72, 0, 0, 0},
	{"jupiter", 7.45, 0.88, 0.42, 1.95, 24.79, 0, 0, 0},
	{"saturn", 9.75, 0.72, 0.30, 1.62, 10.44, 2.05, 3.65, 0.42},
	{"uranus", 11.75, 0.54, 0.21, 1.72, 8.69, 2.15, 2.75, 1.15},
	{"neptun", 13.40, 0.52, 0.16, 1.76, 11.15, 0, 0, 0},
}
