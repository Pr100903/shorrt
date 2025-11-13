package utils
import (
	"crypto/sha256"
	"encoding/base64"
)
func GenerateShortCode(longURL, username string) string {
	// Create a SHA-256 hash of the long URL
	input := longURL + username
	hasher := sha256.New()
	hasher.Write([]byte(input))
	hashBytes := hasher.Sum(nil)
	encoded:= base64.URLEncoding.EncodeToString(hashBytes)
	return encoded[:7] // Return first 7 characters for the short code
}