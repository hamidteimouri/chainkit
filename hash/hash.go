package hash

import (
	"crypto/sha256"
	"encoding/hex"
)

// Sha256 returns the SHA-256 hash of the input data.
func Sha256(data []byte) []byte {
	sum := sha256.Sum256(data)
	return sum[:]
}

// DoubleSha256 returns SHA-256(SHA-256(data)).
func DoubleSha256(data []byte) []byte {
	first := sha256.Sum256(data)
	second := sha256.Sum256(first[:])

	return second[:]
}

// Sha256Hex returns the SHA-256 hash as a hex string.
func Sha256Hex(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

// DoubleSha256Hex returns the double SHA-256 hash as a hex string.
func DoubleSha256Hex(data []byte) string {
	first := sha256.Sum256(data)
	second := sha256.Sum256(first[:])

	return hex.EncodeToString(second[:])
}

// DoubleSha256First4 returns the first 4 bytes of a double SHA-256 hash.
func DoubleSha256First4(data []byte) [4]byte {
	first := sha256.Sum256(data)
	second := sha256.Sum256(first[:])

	var out [4]byte

	copy(out[:], second[:4])

	return out
}
