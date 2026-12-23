package atlas

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
)

func Weight(gravity float64, mass int) float64 { return float64(mass) * gravity / 9.81 }

func Fingerprint(slug string, mass int) string {
	input := []byte("alela-solar-v1:" + slug + ":")
	input = binary.LittleEndian.AppendUint32(input, uint32(mass))
	digest := sha256.Sum256(input)
	return hex.EncodeToString(digest[:8])
}
