package utils

import (
	"crypto/rand"
	"fmt"
)

// GenerateID 生成简单的 ID（生产环境建议使用 UUID）
func GenerateID() string {
	b := make([]byte, 16)
	rand.Read(b)
	return fmt.Sprintf("%x", b)
}

