package atlas

import "math"

const Tau = 2 * math.Pi

type Vector struct{ X, Y, Z float64 }

func (a Vector) Sub(b Vector) Vector  { return Vector{a.X - b.X, a.Y - b.Y, a.Z - b.Z} }
func (a Vector) dot(b Vector) float64 { return a.X*b.X + a.Y*b.Y + a.Z*b.Z }

type Projection struct {
	Eye, forward, right, up Vector
	CenterX, CenterY, Focal float64
}

func Camera(yaw, pitch, distance, width, height float64) Projection {
	sy, cy := math.Sincos(yaw)
	sp, cp := math.Sincos(pitch)
	out := Vector{cp * sy, sp, cp * cy}
	return Projection{
		Eye:     Vector{out.X * distance, out.Y * distance, out.Z * distance},
		forward: Vector{-out.X, -out.Y, -out.Z},
		right:   Vector{cy, 0, -sy}, up: Vector{-sp * sy, cp, -sp * cy},
		CenterX: width * .5, CenterY: height * .5, Focal: height * .5 / math.Tan(.36),
	}
}

func (p Projection) Project(point Vector) (x, y, depth float64) {
	v := point.Sub(p.Eye)
	depth = v.dot(p.forward)
	if depth <= .05 {
		return 0, 0, depth
	}
	scale := p.Focal / depth
	return p.CenterX + v.dot(p.right)*scale, p.CenterY - v.dot(p.up)*scale, depth
}

func Orbit(radius, angle, tilt float64) Vector {
	s, c := math.Sincos(angle)
	st, ct := math.Sincos(tilt)
	return Vector{radius * c, radius * s * st, radius * s * ct}
}

func Bounded(value, fallback, lower, upper float64) float64 {
	if math.IsNaN(value) || math.IsInf(value, 0) {
		return fallback
	}
	return math.Max(lower, math.Min(upper, value))
}
