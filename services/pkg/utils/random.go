package utils

import (
	cryptoRand "crypto/rand"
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
