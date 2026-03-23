package utils

import (
	"crypto/sha256"
	"encoding/hex"
)

// HashPIN generates a SHA-256 hash of the input PIN and returns string.
func HashPIN(pin string) string {
	hash := sha256.Sum256([]byte(pin))
	return hex.EncodeToString(hash[:])
}

// CheckPIN compares a plaintext PIN with a stored hashed PIN.
func CheckPIN(pin, storedHash string) bool {
	return HashPIN(pin) == storedHash
}
