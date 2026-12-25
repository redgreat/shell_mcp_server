package utils

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"io"
	"strings"

	"golang.org/x/crypto/bcrypt"
)

const (
	accessKeyPrefixTag = "smcp_"
)

// HashPassword 使用 bcrypt 对密码进行哈希存储。
func HashPassword(plain string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(plain), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(bytes), nil
}

// VerifyPassword 校验明文密码与 bcrypt 哈希是否匹配。
func VerifyPassword(plain, hash string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(plain)) == nil
}

// GenerateAccessKey 生成随机 MCP 访问密钥，返回明文（仅创建时展示一次）、前缀与 SHA-256 哈希。
func GenerateAccessKey() (plain string, prefix string, hash string, err error) {
	buf := make([]byte, 24)
	if _, err = rand.Read(buf); err != nil {
		return "", "", "", fmt.Errorf("生成随机密钥失败: %w", err)
	}
	plain = accessKeyPrefixTag + hex.EncodeToString(buf)
	prefix = BuildAccessKeyPrefix(plain)
	hash = HashAccessKey(plain)
	return plain, prefix, hash, nil
}

// BuildAccessKeyPrefix 提取用于列表展示的脱敏前缀（例如 smcp_1a2b3c...）。
func BuildAccessKeyPrefix(plain string) string {
	plain = strings.TrimSpace(plain)
	if len(plain) <= 12 {
		return plain
	}
	return plain[:12] + "..."
}

// HashAccessKey 计算访问密钥的 SHA-256 十六进制摘要。
func HashAccessKey(plain string) string {
	sum := sha256.Sum256([]byte(strings.TrimSpace(plain)))
	return hex.EncodeToString(sum[:])
}

// DeriveAESKey 将任意长度的 masterKey 通过 SHA-256 派生为 32 字节 AES-256 密钥。
func DeriveAESKey(masterKey string) []byte {
	sum := sha256.Sum256([]byte(masterKey))
	return sum[:]
}

// EncryptSecret 使用 AES-256-GCM 加密敏感凭据（SSH 密码、私钥、API Key）。
func EncryptSecret(plainText, masterKey string) (string, error) {
	if plainText == "" {
		return "", nil
	}
	key := DeriveAESKey(masterKey)
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}
	sealed := gcm.Seal(nonce, nonce, []byte(plainText), []byte("shell-mcp-secret-v1"))
	return "v1:" + base64.StdEncoding.EncodeToString(sealed), nil
}

// DecryptSecret 使用 AES-256-GCM 解密凭据。
func DecryptSecret(cipherText, masterKey string) (string, error) {
	if cipherText == "" {
		return "", nil
	}
	raw := strings.TrimPrefix(cipherText, "v1:")
	data, err := base64.StdEncoding.DecodeString(raw)
	if err != nil {
		return "", fmt.Errorf("解密载荷 base64 解码失败: %w", err)
	}
	key := DeriveAESKey(masterKey)
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	nonceSize := gcm.NonceSize()
	if len(data) < nonceSize {
		return "", fmt.Errorf("密文格式无效")
	}
	nonce, ciphertext := data[:nonceSize], data[nonceSize:]
	plain, err := gcm.Open(nil, nonce, ciphertext, []byte("shell-mcp-secret-v1"))
	if err != nil {
		return "", fmt.Errorf("解密失败，请确认 master_key 是否匹配: %w", err)
	}
	return string(plain), nil
}
