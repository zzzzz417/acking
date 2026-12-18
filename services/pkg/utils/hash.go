package utils

import (
	"crypto/sha256"
	"encoding/hex"

	"golang.org/x/crypto/bcrypt"
)

// SHA256q Small data, fast hash
func SHA256q(data string) string {
	res := sha256.Sum256([]byte(data))
	return string(res[:])
}

// SHA256Hex returns the lowercase hexadecimal SHA-256 digest of data.
// It suits high-entropy secrets such as random tokens and client secrets, not user passwords.
func SHA256Hex(data string) string {
	res := sha256.Sum256([]byte(data))
	return hex.EncodeToString(res[:])
}

// BcryptGen Register: Generate the hash (the salt is already embedded in the result and does not need to be stored separately)
func BcryptGen(pw string) (string, error) {
	b, err := bcrypt.GenerateFromPassword([]byte(pw), bcrypt.DefaultCost)
	return string(b), err
}

// BcryptVerify Salted hash validation
func BcryptVerify(hash, pw string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(pw)) == nil
}
