package utils

import (
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

// JWTClaims 后台管理端 JWT 载荷。
type JWTClaims struct {
	UserID       uint   `json:"user_id"`
	Username     string `json:"username"`
	RoleCode     string `json:"role_code"`
	TokenVersion int    `json:"token_version"`
	JTI          string `json:"jti"`
	jwt.RegisteredClaims
}

// GenerateJWT 签发带唯一 JTI 与版本号的 HS256 管理端令牌。
func GenerateJWT(secret string, userID uint, username, roleCode string, tokenVersion int, expire time.Duration) (tokenString string, jti string, expiresAt time.Time, err error) {
	jti = uuid.NewString()
	now := time.Now()
	expiresAt = now.Add(expire)

	claims := JWTClaims{
		UserID:       userID,
		Username:     username,
		RoleCode:     roleCode,
		TokenVersion: tokenVersion,
		JTI:          jti,
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(expiresAt),
			ID:        jti,
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err = token.SignedString([]byte(secret))
	if err != nil {
		return "", "", time.Time{}, fmt.Errorf("签发 JWT 失败: %w", err)
	}
	return tokenString, jti, expiresAt, nil
}

// ParseJWT 解析并校验管理端 JWT。
func ParseJWT(tokenString, secret string) (*JWTClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &JWTClaims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("不支持的签名算法: %v", token.Header["alg"])
		}
		return []byte(secret), nil
	})
	if err != nil {
		return nil, err
	}
	claims, ok := token.Claims.(*JWTClaims)
	if !ok || !token.Valid {
		return nil, fmt.Errorf("无效令牌")
	}
	return claims, nil
}
