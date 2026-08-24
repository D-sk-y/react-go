package security

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"errors"
)

// Encryptor 负责对称加密与哈希（基于配置中的 secret）
// email 等敏感字段需要可逆取回，用 AES-GCM 对称加密；
// 同时为支持等值查询，对明文做 HMAC-SHA256 生成稳定哈希存入 email_hash 列。
type Encryptor struct {
	aesKey []byte // 32 字节 AES-256 密钥
	hmacKey []byte // HMAC 用的密钥（可与 aesKey 相同）
}

// NewEncryptor 用 32 字节的 secret 构造加密器
func NewEncryptor(secret string) (*Encryptor, error) {
	if len(secret) != 32 {
		return nil, errors.New("secret must be 32 bytes for AES-256")
	}
	return &Encryptor{
		aesKey:  []byte(secret),
		hmacKey: []byte(secret),
	}, nil
}

// Encrypt 加密明文，返回 nonce + 密文（拼接为单个 []byte）
func (e *Encryptor) Encrypt(plain string) ([]byte, error) {
	block, err := aes.NewCipher(e.aesKey)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return nil, err
	}
	// Seal 会把 nonce 前置拼接密文+tag
	return gcm.Seal(nonce, nonce, []byte(plain), nil), nil
}

// Decrypt 解密 Encrypt 产出的密文
func (e *Encryptor) Decrypt(cipherText []byte) (string, error) {
	block, err := aes.NewCipher(e.aesKey)
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	ns := gcm.NonceSize()
	if len(cipherText) < ns {
		return "", errors.New("cipher text too short")
	}
	nonce, ct := cipherText[:ns], cipherText[ns:]
	plain, err := gcm.Open(nil, nonce, ct, nil)
	if err != nil {
		return "", err
	}
	return string(plain), nil
}

// Hash 生成 HMAC-SHA256（用于等值查询，不可逆推回明文）
func (e *Encryptor) Hash(plain string) []byte {
	mac := hmac.New(sha256.New, e.hmacKey)
	mac.Write([]byte(plain))
	return mac.Sum(nil)
}

// HashHex 返回十六进制字符串形式的 HMAC-SHA256（便于存入 CHAR(64) 列）
func (e *Encryptor) HashHex(plain string) string {
	h := e.Hash(plain)
	const hexChars = "0123456789abcdef"
	out := make([]byte, len(h)*2)
	for i, b := range h {
		out[i*2] = hexChars[b>>4]
		out[i*2+1] = hexChars[b&0x0f]
	}
	return string(out)
}
