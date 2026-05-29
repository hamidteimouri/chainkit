package base58

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"math/big"
)

const alphabet = "123456789ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz"

var (
	bigRadix = big.NewInt(58)
	bigZero  = big.NewInt(0)

	b58 = []byte(alphabet)

	indexes [128]int
)

func init() {
	for i := range indexes {
		indexes[i] = -1
	}

	for i, b := range b58 {
		indexes[b] = i
	}
}

// Encode encodes bytes into a Base58 string.
func Encode(input []byte) string {
	if len(input) == 0 {
		return ""
	}

	x := new(big.Int).SetBytes(input)

	mod := new(big.Int)

	var result []byte

	for x.Cmp(bigZero) > 0 {
		x.DivMod(x, bigRadix, mod)
		result = append(result, b58[mod.Int64()])
	}

	// Preserve leading zeroes.
	for _, b := range input {
		if b != 0x00 {
			break
		}

		result = append(result, b58[0])
	}

	reverseBytes(result)

	return string(result)
}

// Decode decodes a Base58 string into bytes.
func Decode(input string) ([]byte, error) {
	if input == "" {
		return []byte{}, nil
	}

	result := big.NewInt(0)

	for i := 0; i < len(input); i++ {
		ch := input[i]

		if ch >= 128 || indexes[ch] == -1 {
			return nil, errors.New("invalid base58 character")
		}

		result.Mul(result, bigRadix)
		result.Add(result, big.NewInt(int64(indexes[ch])))
	}

	decoded := result.Bytes()

	// Restore leading zeroes.
	leadingZeros := 0

	for leadingZeros < len(input) && input[leadingZeros] == b58[0] {
		leadingZeros++
	}

	if leadingZeros > 0 {
		decoded = append(make([]byte, leadingZeros), decoded...)
	}

	return decoded, nil
}

// CheckEncode encodes bytes into Base58Check format with a version byte.
func CheckEncode(input []byte, version byte) string {
	b := make([]byte, 0, 1+len(input)+4)

	b = append(b, version)
	b = append(b, input...)

	sum := checksum(b)

	b = append(b, sum[:]...)

	return Encode(b)
}

// CheckEncodeRaw encodes bytes into Base58Check format without a version byte.
func CheckEncodeRaw(input []byte) string {
	b := make([]byte, 0, len(input)+4)

	b = append(b, input...)

	sum := checksum(b)

	b = append(b, sum[:]...)

	return Encode(b)
}

// CheckDecode decodes a Base58Check string and validates its checksum.
func CheckDecode(input string) (result []byte, version byte, err error) {
	decoded, err := Decode(input)
	if err != nil {
		return nil, 0, err
	}

	if len(decoded) < 5 {
		return nil, 0, errors.New("invalid input length")
	}

	payload := decoded[:len(decoded)-4]
	checksumBytes := decoded[len(decoded)-4:]

	expected := checksum(payload)

	for i := 0; i < 4; i++ {
		if checksumBytes[i] != expected[i] {
			return nil, 0, errors.New("checksum mismatch")
		}
	}

	version = payload[0]
	result = payload[1:]

	return result, version, nil
}

// checksum returns the first 4 bytes of a double SHA-256 hash.
func checksum(input []byte) [4]byte {
	first := sha256.Sum256(input)
	second := sha256.Sum256(first[:])

	var out [4]byte

	copy(out[:], second[:4])

	return out
}

func reverseBytes(b []byte) {
	for i, j := 0, len(b)-1; i < j; i, j = i+1, j-1 {
		b[i], b[j] = b[j], b[i]
	}
}

// HexToCheckEncode encodes a hex string into Base58Check format.
func HexToCheckEncode(hexStr string) (string, error) {
	data, err := hex.DecodeString(hexStr)
	if err != nil {
		return "", err
	}

	return CheckEncodeRaw(data), nil
}

// CheckDecodeToHex decodes a Base58Check string into a hex string.
func CheckDecodeToHex(input string) (string, error) {
	decoded, _, err := CheckDecode(input)
	if err != nil {
		return "", err
	}

	return hex.EncodeToString(decoded), nil
}
