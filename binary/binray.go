package binary

import "encoding/binary"

// Uint16ToBytesBE converts uint16 to big-endian bytes.
func Uint16ToBytesBE(v uint16) []byte {
	b := make([]byte, 2)

	binary.BigEndian.PutUint16(b, v)

	return b
}

// Uint32ToBytesBE converts uint32 to big-endian bytes.
func Uint32ToBytesBE(v uint32) []byte {
	b := make([]byte, 4)

	binary.BigEndian.PutUint32(b, v)

	return b
}

// Uint64ToBytesBE converts uint64 to big-endian bytes.
func Uint64ToBytesBE(v uint64) []byte {
	b := make([]byte, 8)

	binary.BigEndian.PutUint64(b, v)

	return b
}

// Uint16ToBytesLE converts uint16 to little-endian bytes.
func Uint16ToBytesLE(v uint16) []byte {
	b := make([]byte, 2)

	binary.LittleEndian.PutUint16(b, v)

	return b
}

// Uint32ToBytesLE converts uint32 to little-endian bytes.
func Uint32ToBytesLE(v uint32) []byte {
	b := make([]byte, 4)

	binary.LittleEndian.PutUint32(b, v)

	return b
}

// Uint64ToBytesLE converts uint64 to little-endian bytes.
func Uint64ToBytesLE(v uint64) []byte {
	b := make([]byte, 8)

	binary.LittleEndian.PutUint64(b, v)

	return b
}

// BytesToUint16BE converts big-endian bytes to uint16.
func BytesToUint16BE(b []byte) uint16 {
	return binary.BigEndian.Uint16(b)
}

// BytesToUint32BE converts big-endian bytes to uint32.
func BytesToUint32BE(b []byte) uint32 {
	return binary.BigEndian.Uint32(b)
}

// BytesToUint64BE converts big-endian bytes to uint64.
func BytesToUint64BE(b []byte) uint64 {
	return binary.BigEndian.Uint64(b)
}

// BytesToUint16LE converts little-endian bytes to uint16.
func BytesToUint16LE(b []byte) uint16 {
	return binary.LittleEndian.Uint16(b)
}

// BytesToUint32LE converts little-endian bytes to uint32.
func BytesToUint32LE(b []byte) uint32 {
	return binary.LittleEndian.Uint32(b)
}

// BytesToUint64LE converts little-endian bytes to uint64.
func BytesToUint64LE(b []byte) uint64 {
	return binary.LittleEndian.Uint64(b)
}
