package crypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"io"
)

// Encrypt 加密訊息
func Encrypt(plaintext string, key string) (string, error) {
	block, err := aes.NewCipher([]byte(key))
	if err != nil {
		return "", err
	}

	// 準備明文
	plaintextBytes := []byte(plaintext)
	
	// 建立 GCM 模式
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}

	// 生成隨機 nonce
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}

	// 加密並附加 nonce
	ciphertext := gcm.Seal(nonce, nonce, plaintextBytes, nil)
	
	// 轉為 base64 便於傳輸
	return base64.StdEncoding.EncodeToString(ciphertext), nil
}
