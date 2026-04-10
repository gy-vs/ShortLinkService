package utils

import (
	"math/rand"
	"time"
)

const base62Chars = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"

func init() {
	rand.New(rand.NewSource(time.Now().UnixNano()))
}

func GenerateShortCode(length int) string {
	result := make([]byte, length)
	for i := range result {
		result[i] = base62Chars[rand.Intn(len(base62Chars))]
	}
	return string(result)
}
