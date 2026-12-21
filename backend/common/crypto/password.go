package crypto

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"math/big"
)

const (
	saltBytes      = 16
	hashIterations = 12000
	codeAlphabet   = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"
)

// GenerateSalt returns a random hex-encoded salt string.
func GenerateSalt() (string, error) {
	b := make([]byte, saltBytes)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// HashPassword computes an iterated salted SHA-256 hash using the given salt.
func HashPassword(password, salt string) string {
	data := []byte(salt + ":" + password)
	sum := sha256.Sum256(data)
	for i := 1; i < hashIterations; i++ {
		buf := make([]byte, len(sum)+len(data))
		copy(buf, sum[:])
		copy(buf[len(sum):], data)
		sum = sha256.Sum256(buf)
	}
	return hex.EncodeToString(sum[:])
}

// VerifyPassword compares a plaintext password against a stored salt and hash in constant time.
func VerifyPassword(password, salt, expectedHash string) bool {
	if salt == "" || expectedHash == "" {
		return false
	}
	got := HashPassword(password, salt)
	return subtle.ConstantTimeCompare([]byte(got), []byte(expectedHash)) == 1
}

// GenerateInviteCode generates a random human-friendly uppercase code of length n.
func GenerateInviteCode(n int) (string, error) {
	if n <= 0 {
		return "", errors.New("code length must be positive")
	}
	out := make([]byte, n)
	max := big.NewInt(int64(len(codeAlphabet)))
	for i := 0; i < n; i++ {
		idx, err := rand.Int(rand.Reader, max)
		if err != nil {
			return "", err
		}
		out[i] = codeAlphabet[idx.Int64()]
	}
	return string(out), nil
}
