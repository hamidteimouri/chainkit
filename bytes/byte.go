package bytes

// LeftPad pads the slice with leading zeroes to the given length.
func LeftPad(slice []byte, length int) []byte {
	if len(slice) >= length {
		return slice
	}

	padded := make([]byte, length)

	copy(padded[length-len(slice):], slice)

	return padded
}

// RightPad pads the slice with trailing zeroes to the given length.
func RightPad(slice []byte, length int) []byte {
	if len(slice) >= length {
		return slice
	}

	padded := make([]byte, length)

	copy(padded, slice)

	return padded
}

// Reverse reverses the byte slice in place.
func Reverse(b []byte) {
	for i, j := 0, len(b)-1; i < j; i, j = i+1, j-1 {
		b[i], b[j] = b[j], b[i]
	}
}
