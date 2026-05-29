# ChainKit

A lightweight Go toolkit for cryptocurrency and blockchain utilities.

ChainKit provides low-level, dependency-free helpers for working with common encoding formats and cryptographic
primitives used across blockchain systems.

---

## ✨ Features

- Hex encoding / decoding
- Base64 conversion
- Base58 encoding / decoding
- Base58Check support
- Hex utilities (prefix handling, validation)
- Byte helpers (padding, conversion-ready design)

---

## 📦 Packages

### `hex`

Utilities for working with hexadecimal strings.

- Encode / Decode hex
- Add / remove `0x` prefix
- Hex validation

---

### `base58`

Base58 encoding and decoding (Bitcoin-style alphabet).

- Encode / Decode Base58
- Base58Check encode / decode
- Checksum validation (double SHA-256)

---

### `hash`

Common hashing utilities.

- SHA256
- Double SHA256
- Hex output helpers

---

### `bytes`

Byte manipulation helpers.

- Left / right padding
- Reverse bytes

---

### `binary`

Endian-aware numeric conversions.

- Uint ↔ bytes (BE / LE)

---

## Example:

### Base58
```go
encoded := base58.Encode([]byte("hello world"))
decoded, _ := base58.Decode(encoded)
```

### Base58 Check
```go
addr := base58.CheckEncode([]byte("payload"), 0x41)
decoded, version, err := base58.CheckDecode(addr)
```
### Hashing
```go
h := hash.Sha256([]byte("data"))
d := hash.DoubleSha256([]byte("data"))
```
---
## ⚡ Design Goals
- No external dependencies
- Crypto-focused utilities
- Deterministic behavior
- Easy to embed in blockchain projects
- Minimal and fast


## 🚀 Use Cases
- Wallet development
- Blockchain integrations
- Address encoding/decoding
- Transaction serialization helpers
- Crypto infrastructure tooling
---
### ⚠️ Notes

This library does **not** include:

- secp256k1 implementation
- transaction builders
- ABI parsing
- full blockchain SDK logic

It is intentionally focused on low-level primitives only.

--- 
🧠 Philosophy

"Keep crypto primitives small, reusable, and dependency-free."

---

## 📄 License

This project is licensed under the MIT License.

This means you are free to:
- Use it in personal or commercial projects
- Modify and distribute it
- Include it in closed-source software

The only requirement is to keep the original copyright notice
and license text in any copy or substantial part of the code.
