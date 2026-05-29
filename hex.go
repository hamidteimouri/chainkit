package chainkit

import (
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"strings"
)

// Base64ToHex converts a Base64 string into a hex string.
func Base64ToHex(s string) (string, error) {
	b, err := base64.StdEncoding.DecodeString(s)
	if err != nil {
		return "", err
	}

	return hex.EncodeToString(b), nil
}

// HexToBase64 converts a hex string into a Base64 string.
func HexToBase64(s string) (string, error) {
	b, err := DecodeHex(s)
	if err != nil {
		return "", err
	}

	return base64.StdEncoding.EncodeToString(b), nil
}

// EncodeHex encodes bytes into a hex string.
func EncodeHex(b []byte) string {
	return hex.EncodeToString(b)
}

// EncodeHexWithPrefix encodes bytes into a hex string with 0x prefix.
func EncodeHexWithPrefix(b []byte) string {
	return "0x" + EncodeHex(b)
}

// DecodeHex decodes a hex string into bytes.
// It supports optional 0x prefix and odd-length hex strings.
func DecodeHex(s string) ([]byte, error) {
	s = TrimPrefix(s)

	if len(s)%2 != 0 {
		s = "0" + s
	}

	b, err := hex.DecodeString(s)
	if err != nil {
		return nil, fmt.Errorf("invalid hex string: %w", err)
	}

	return b, nil
}

// IsHex reports whether the string is a valid hex string.
func IsHex(s string) bool {
	s = TrimPrefix(s)

	if len(s)%2 != 0 {
		return false
	}

	for i := 0; i < len(s); i++ {
		if !isHexChar(s[i]) {
			return false
		}
	}

	return true
}

// HasHexPrefix reports whether the string starts with 0x or 0X.
func HasHexPrefix(s string) bool {
	return strings.HasPrefix(s, "0x") || strings.HasPrefix(s, "0X")
}

// TrimPrefix removes the 0x or 0X prefix from a hex string.
func TrimPrefix(input string) string {
	input = strings.TrimPrefix(input, "0x")
	input = strings.TrimPrefix(input, "0X")

	return input
}

func isHexChar(c byte) bool {
	return ('0' <= c && c <= '9') ||
		('a' <= c && c <= 'f') ||
		('A' <= c && c <= 'F')
}
