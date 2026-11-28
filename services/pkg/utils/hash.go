package utils

import (
	"crypto/sha256"

	"golang.org/x/crypto/bcrypt"
)

// SHA256q Small data, fast hash
func SHA256q(data string) string {
	res := sha256.Sum256([]byte(data))
	return string(res[:])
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
