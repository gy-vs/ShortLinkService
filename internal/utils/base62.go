package utils

import (
	"strings"
	"sync/atomic"
	"time"
)

const base62Chars = "0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"

var counter uint64

func Encode(num uint64) string {
	if num == 0 {
		return string(base62Chars[0])
	}

	var result strings.Builder
	base := uint64(62)

	for num > 0 {
		remainder := num % base
		result.WriteByte(base62Chars[remainder])
		num = num / base
	}

	return reverse(result.String())
}

func Decode(str string) uint64 {
	var result uint64
	base := uint64(62)

	for _, char := range str {
		result = result*base + uint64(strings.IndexRune(base62Chars, char))
	}

	return result
}

func reverse(s string) string {
	runes := []rune(s)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}
	return string(runes)
}

func GenerateCode() string {
	newCounter := atomic.AddUint64(&counter, 1)
	// 使用纳秒时间戳的后缀 + 计数器，确保6位长度
	uniqueNum := newCounter % 56800235584 // 62^6 = 56800235584
	if uniqueNum == 0 {
		uniqueNum = 1
	}
	code := Encode(uniqueNum)
	// 确保6位长度，不足前面补0
	for len(code) < 6 {
		code = "0" + code
	}
	return code
}

func GenerateCustomCode(num uint64) string {
	return Encode(num)
}

func init() {
	counter = uint64(time.Now().UnixNano())
}
