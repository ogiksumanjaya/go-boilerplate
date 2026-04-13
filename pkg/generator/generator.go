package generator

import (
	"crypto/rand"
	"math/big"
)

const (
	charsetCode  = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789" // without 0,O, 1,I to avoid confusion
	charsetToken = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
)

// GenerateCode generates a short, readable random string (e.g. for PK substitution).
func GenerateCode(length int) string {
	b := make([]byte, length)
	charLen := big.NewInt(int64(len(charsetCode)))
	for i := 0; i < length; i++ {
		idx, _ := rand.Int(rand.Reader, charLen)
		b[i] = charsetCode[idx.Int64()]
	}
	return string(b)
}

// GeneratePrefixedCode generates a readable random string with a given prefix.
// Total length (prefix + random suffix) is capped at maxLen.
func GeneratePrefixedCode(prefix string, maxLen int) string {
	suffixLen := maxLen - len(prefix)
	if suffixLen < 1 {
		return prefix[:maxLen]
	}
	return prefix + GenerateCode(suffixLen)
}

// GenerateToken generates an alphanumeric secure random string.
func GenerateToken(length int) string {
	b := make([]byte, length)
	charLen := big.NewInt(int64(len(charsetToken)))
	for i := 0; i < length; i++ {
		idx, _ := rand.Int(rand.Reader, charLen)
		b[i] = charsetToken[idx.Int64()]
	}
	return string(b)
}
