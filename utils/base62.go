package utils

import (
	"math/rand"
	"time"
)

const base62Chars = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"
const codeLength = 6

func init() {
	rand.Seed(time.Now().UnixNano())
}

func GenerateBase62Code() string {
	result := make([]byte, codeLength)
	for i := range result {
		result[i] = base62Chars[rand.Intn(len(base62Chars))]
	}
	return string(result)
}
