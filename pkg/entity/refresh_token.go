package entity

import "time"

// RefreshToken 对应数据库 refresh_tokens 表
// TokenHash 存的是明文 token 的 SHA-256 哈希（hex），明文 token 永不入库
type RefreshToken struct {
	ID        int64     `json:"id"`
	UserID    int       `json:"user_id"`
	TokenHash string    `json:"-"`
	ExpiresAt time.Time `json:"expires_at"`
	CreatedAt time.Time `json:"created_at"`
	Revoked   bool      `json:"revoked"`
}

func NewRefreshToken(userID int, tokenHash string, expiresAt time.Time) *RefreshToken {
	return &RefreshToken{UserID: userID, TokenHash: tokenHash, ExpiresAt: expiresAt}
}

func (r *RefreshToken) GetID() int64    { return r.ID }
func (r *RefreshToken) GetUserID() int  { return r.UserID }
func (r *RefreshToken) IsRevoked() bool { return r.Revoked }
func (r *RefreshToken) IsExpired() bool { return time.Now().After(r.ExpiresAt) }
