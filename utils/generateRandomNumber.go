package utils

import (
	"crypto/rand"
	"math/big"
)

const passwordCharset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789!@#$%^&*()_+"

func GenerateRandomPassword(length int) string {
	password := make([]byte, length)
	n := big.NewInt(int64(len(passwordCharset)))
	for i := range password {
		index, err := rand.Int(rand.Reader, n)
		if err != nil {
			return ""
		}
		password[i] = passwordCharset[index.Int64()]
	}
	return string(password)
}
