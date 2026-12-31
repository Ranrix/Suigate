package util

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
)

const apiKeyPrefix = "sui_"

// GenerateApiKey 生成一个新的 API Key 明文及其 SHA-256 哈希
// 明文格式: sui_<64位hex>，仅在创建时返回一次，不落库、不可再次获取
func GenerateApiKey() (plainKey string, keyHash string, err error) {
	raw := make([]byte, 32)
	if _, err = rand.Read(raw); err != nil {
		return "", "", err
	}
	plainKey = apiKeyPrefix + hex.EncodeToString(raw)

	sum := sha256.Sum256([]byte(plainKey))
	keyHash = hex.EncodeToString(sum[:]) // 64位hex，正好匹配 key_hash VARCHAR(64)
	return plainKey, keyHash, nil
}
