package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// 自定义错误
var (
	ErrInvalidToken = errors.New("invalid token")
	ErrExpiredToken = errors.New("token expired")
)

// Claims JWT 的自定义 claims，承载用户身份
type Claims struct {
	UserID   int    `json:"uid"`
	Username string `json:"usr"`
	jwt.RegisteredClaims
}

// Service 负责签发/校验 access token（JWT）以及生成/哈希 refresh token
type Service struct {
	secret     []byte        // JWT HS256 签名密钥
	accessTTL  time.Duration // access token 有效期
	refreshTTL time.Duration // refresh token 有效期
}

// New 用 secret 构造 auth 服务，accessTTL/refreshTTL 形如 "15m"/"168h"
func New(secret, accessTTL, refreshTTL string) (*Service, error) {
	at, err := time.ParseDuration(accessTTL)
	if err != nil {
		return nil, fmt.Errorf("invalid access_ttl: %w", err)
	}
	rt, err := time.ParseDuration(refreshTTL)
	if err != nil {
		return nil, fmt.Errorf("invalid refresh_ttl: %w", err)
	}
	if len(secret) == 0 {
		return nil, errors.New("secret must not be empty")
	}
	return &Service{
		secret:     []byte(secret),
		accessTTL:  at,
		refreshTTL: rt,
	}, nil
}

// AccessTTL 返回 access token 有效期
func (s *Service) AccessTTL() time.Duration { return s.accessTTL }

// RefreshTTL 返回 refresh token 有效期
func (s *Service) RefreshTTL() time.Duration { return s.refreshTTL }

// IssueAccessToken 签发 JWT access token
func (s *Service) IssueAccessToken(userID int, username string) (string, time.Time, error) {
	now := time.Now()
	exp := now.Add(s.accessTTL)
	claims := Claims{
		UserID:   userID,
		Username: username,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(exp),
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString(s.secret)
	if err != nil {
		return "", time.Time{}, err
	}
	return signed, exp, nil
}

// ParseAccessToken 校验并解析 access token，返回 claims
func (s *Service) ParseAccessToken(tokenStr string) (*Claims, error) {
	claims := &Claims{}
	_, err := jwt.ParseWithClaims(tokenStr, claims, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, ErrInvalidToken
		}
		return s.secret, nil
	})
	if err != nil {
		return nil, ErrInvalidToken
	}
	return claims, nil
}

// GenerateRefreshToken 生成随机 refresh token 明文（32 字节随机数 → hex）
// 此明文直接返回给客户端，库中只存它的哈希
func (s *Service) GenerateRefreshToken() (string, time.Time, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", time.Time{}, err
	}
	exp := time.Now().Add(s.refreshTTL)
	return hex.EncodeToString(b), exp, nil
}

// HashRefreshToken 对明文 refresh token 做 SHA-256（存库/查库用，不可逆推）
func (s *Service) HashRefreshToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}
