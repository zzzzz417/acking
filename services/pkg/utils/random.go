package utils

import (
	cryptoRand "crypto/rand"
	"encoding/base64"
	"math/big"
)

const digits = "0123456789"

// RandCodes 生成密码学安全的随机数字字符串
func RandCodes(size uint) (string, error) {
	result := make([]byte, size)
	for i := range result {
		n, err := cryptoRand.Int(cryptoRand.Reader, big.NewInt(10))
		if err != nil {
			return "", err
		}
		result[i] = digits[n.Int64()]
	}
	return string(result), nil
}

// RandToken returns byteSize bytes from crypto/rand encoded as unpadded base64url text.
// The result is safe for URLs, cookies, and Redis keys; 32 bytes yield 256 bits of entropy.
// A crypto/rand read failure is returned with an empty string.
func RandToken(byteSize uint) (string, error) {
	b := make([]byte, byteSize)
	if _, err := cryptoRand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

// RandNum 生成 [low, high] 范围内的密码学安全随机整数
//func RandNum(low int, high int) int {
//	if low >= high {
//		return low
//	}
//	n, err := cryptoRand.Int(cryptoRand.Reader, big.NewInt(int64(high-low+1)))
//	if err != nil {
//		panic("crypto/rand failed: " + err.Error())
//	}
//	return low + int(n.Int64())
//}
