package auth

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"

	"golang.org/x/crypto/bcrypt"
)

// HashPasswordWithPepper computes HMAC-SHA256(password, pepper) and bcrypt-hashes the HMAC result.
func HashPasswordWithPepper(password string, pepper []byte, bcryptCost int) (string, error) {
	// 1) Compute HMAC-SHA256(password, pepper)
	mac := hmac.New(sha256.New, pepper)
	_, _ = mac.Write([]byte(password))
	sum := mac.Sum(nil)               // 32 bytes
	sumHex := hex.EncodeToString(sum) // turn into a stable string for bcrypt input

	// 2) bcrypt-hash the HMAC output
	hashed, err := bcrypt.GenerateFromPassword([]byte(sumHex), bcryptCost)
	if err != nil {
		return "", err
	}
	return string(hashed), nil
}

// ComparePasswordWithPepper verifies password against the stored bcrypt hash
func ComparePasswordWithPepper(storedHash string, password string, pepper []byte) error {
	mac := hmac.New(sha256.New, pepper)
	_, _ = mac.Write([]byte(password))
	sum := mac.Sum(nil)
	sumHex := hex.EncodeToString(sum)
	return bcrypt.CompareHashAndPassword([]byte(storedHash), []byte(sumHex))
}
