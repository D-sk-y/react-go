package worker

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"react-go/pkg/entity"
	"react-go/pkg/security"

	"golang.org/x/crypto/bcrypt"
)

// 用户相关错误
var (
	ErrUserNotFound   = errors.New("user not found")
	ErrUserExists     = errors.New("user already exists")
	ErrTokenNotFound  = errors.New("refresh token not found")
	ErrTokenRevoked   = errors.New("refresh token revoked")
	ErrMemberNotFound = errors.New("member not found")
	ErrForbidden      = errors.New("forbidden: not the owner")
)

type SQLManager struct {
	DB        *sql.DB
	encryptor *security.Encryptor
	mu        sync.Mutex
	ctx       context.Context
}

func NewSQLManager(db *sql.DB, encryptor *security.Encryptor) *SQLManager {
	return &SQLManager{DB: db, encryptor: encryptor}
}

func (s *SQLManager) Close() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.DB.Close()
}

func (s *SQLManager) Initialize(ctx context.Context) error {
	s.ctx = ctx
	return s.initSchema()
}

func (s *SQLManager) Deinitialize() error {
	return nil
}

// initSchema 读取 SQL 文件并执行，用于初始化数据表
// SQL 文件位于 exe 同级的 ../data 目录下（exe 在 build/bin/，sql 在 build/data/）
// SQL 文件中使用 CREATE TABLE IF NOT EXISTS 实现"表不存在则创建"
func (s *SQLManager) initSchema() error {
	execPath, err := os.Executable()
	if err != nil {
		return err
	}
	schemaPath := filepath.Join(filepath.Dir(execPath), "..", "data", "bb.sql")
	content, err := os.ReadFile(schemaPath)
	if err != nil {
		return err
	}

	// 按 ";" 拆分多条 SQL 语句依次执行
	for _, stmt := range strings.Split(string(content), ";") {
		stmt = strings.TrimSpace(stmt)
		if stmt == "" {
			continue
		}
		if _, err := s.DB.Exec(stmt); err != nil {
			return err
		}
	}
	return nil
}

// ===================== 用户 DAO =====================

// CreateUser 创建用户：密码 bcrypt 哈希、email AES-GCM 加密后入库
// 传入的 user.Password / user.Email 为明文
func (s *SQLManager) CreateUser(user *entity.User) error {
	// 用户名查重
	var existingID int
	err := s.DB.QueryRow(
		"SELECT id FROM user WHERE name = ?", user.Name,
	).Scan(&existingID)
	if err == nil {
		return ErrUserExists
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return err
	}

	// email 查重（按 hash 查）
	emailHash := s.encryptor.HashHex(user.Email)
	err = s.DB.QueryRow(
		"SELECT id FROM user WHERE email_hash = ?", emailHash,
	).Scan(&existingID)
	if err == nil {
		return ErrUserExists
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return err
	}

	// 密码哈希
	hashed, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	// email 加密
	emailCipher, err := s.encryptor.Encrypt(user.Email)
	if err != nil {
		return err
	}

	res, err := s.DB.Exec(
		"INSERT INTO user (name, password, email, email_hash) VALUES (?, ?, ?, ?)",
		user.Name, string(hashed), emailCipher, emailHash,
	)
	if err != nil {
		return err
	}
	id, _ := res.LastInsertId()
	user.ID = int(id)
	// 内存对象不再保留明文密码
	user.Password = string(hashed)
	return nil
}

// GetUserByName 按用户名查询，返回的 user.Email 为解密后的明文
func (s *SQLManager) GetUserByName(name string) (*entity.User, error) {
	var (
		u           entity.User
		emailCipher []byte
	)
	err := s.DB.QueryRow(
		"SELECT id, name, password, email, created_at, updated_at FROM user WHERE name = ?",
		name,
	).Scan(&u.ID, &u.Name, &u.Password, &emailCipher, &u.CreatedAt, &u.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrUserNotFound
	}
	if err != nil {
		return nil, err
	}
	if len(emailCipher) > 0 {
		plain, err := s.encryptor.Decrypt(emailCipher)
		if err != nil {
			return nil, err
		}
		u.Email = plain
	}
	return &u, nil
}

// GetUserByID 按主键查询，返回的 user.Email 为解密后的明文
func (s *SQLManager) GetUserByID(id int) (*entity.User, error) {
	var (
		u           entity.User
		emailCipher []byte
	)
	err := s.DB.QueryRow(
		"SELECT id, name, password, email, created_at, updated_at FROM user WHERE id = ?",
		id,
	).Scan(&u.ID, &u.Name, &u.Password, &emailCipher, &u.CreatedAt, &u.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrUserNotFound
	}
	if err != nil {
		return nil, err
	}
	if len(emailCipher) > 0 {
		plain, err := s.encryptor.Decrypt(emailCipher)
		if err != nil {
			return nil, err
		}
		u.Email = plain
	}
	return &u, nil
}

// GetUserByEmail 按 email 查询（通过 email_hash 等值匹配）
func (s *SQLManager) GetUserByEmail(email string) (*entity.User, error) {
	emailHash := s.encryptor.HashHex(email)
	var (
		u           entity.User
		emailCipher []byte
	)
	err := s.DB.QueryRow(
		"SELECT id, name, password, email, created_at, updated_at FROM user WHERE email_hash = ?",
		emailHash,
	).Scan(&u.ID, &u.Name, &u.Password, &emailCipher, &u.CreatedAt, &u.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrUserNotFound
	}
	if err != nil {
		return nil, err
	}
	if len(emailCipher) > 0 {
		plain, err := s.encryptor.Decrypt(emailCipher)
		if err != nil {
			return nil, err
		}
		u.Email = plain
	}
	return &u, nil
}

// UpdatePassword 按用户名更新密码（明文 newPassword，内部 bcrypt 哈希）
func (s *SQLManager) UpdatePassword(name string, newPassword string) error {
	hashed, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	res, err := s.DB.Exec(
		"UPDATE user SET password = ? WHERE name = ?", string(hashed), name,
	)
	if err != nil {
		return err
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return ErrUserNotFound
	}
	return nil
}

// ===================== Refresh Token DAO =====================

// CreateRefreshToken 存储 refresh token（已哈希）及其过期时间
func (s *SQLManager) CreateRefreshToken(rt *entity.RefreshToken) error {
	res, err := s.DB.Exec(
		"INSERT INTO refresh_tokens (user_id, token_hash, expires_at) VALUES (?, ?, ?)",
		rt.UserID, rt.TokenHash, rt.ExpiresAt,
	)
	if err != nil {
		return err
	}
	id, _ := res.LastInsertId()
	rt.ID = id
	return nil
}

// GetRefreshTokenByHash 按明文 token 查询（内部哈希后匹配）
// 返回的 rt 含是否已吊销、是否过期等信息
func (s *SQLManager) GetRefreshTokenByHash(plainToken string) (*entity.RefreshToken, error) {
	hash := sha256Hex(plainToken)
	var rt entity.RefreshToken
	var revoked int
	err := s.DB.QueryRow(
		"SELECT id, user_id, token_hash, expires_at, created_at, revoked FROM refresh_tokens WHERE token_hash = ?",
		hash,
	).Scan(&rt.ID, &rt.UserID, &rt.TokenHash, &rt.ExpiresAt, &rt.CreatedAt, &revoked)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrTokenNotFound
	}
	if err != nil {
		return nil, err
	}
	rt.Revoked = revoked == 1
	return &rt, nil
}

// RevokeRefreshToken 按 ID 吊销 refresh token（登出/换新后旧 token 作废）
func (s *SQLManager) RevokeRefreshToken(id int64) error {
	res, err := s.DB.Exec("UPDATE refresh_tokens SET revoked = 1 WHERE id = ?", id)
	if err != nil {
		return err
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return ErrTokenNotFound
	}
	return nil
}

// RevokeAllRefreshTokens 吊销某用户的所有 refresh token（改密/强制下线用）
func (s *SQLManager) RevokeAllRefreshTokens(userID int) error {
	_, err := s.DB.Exec("UPDATE refresh_tokens SET revoked = 1 WHERE user_id = ?", userID)
	return err
}

// sha256Hex 返回字符串的 SHA-256 十六进制
func sha256Hex(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}

// ===================== Member DAO =====================

// ListMembers 查询成员列表（按 id 升序，支持 limit/offset 分页）
// limit<=0 表示不分页（取全部）
func (s *SQLManager) ListMembers(limit, offset int) ([]*entity.Member, error) {
	q := "SELECT id, name, avatar, genre, preference, created_by, created_at, updated_at FROM member ORDER BY id ASC"
	args := []interface{}{}
	if limit > 0 {
		q += " LIMIT ? OFFSET ?"
		args = append(args, limit, offset)
	}
	rows, err := s.DB.Query(q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []*entity.Member
	for rows.Next() {
		var m entity.Member
		if err := rows.Scan(&m.ID, &m.Name, &m.Avatar, &m.Genre, &m.Preference, &m.CreatedBy, &m.CreatedAt, &m.UpdatedAt); err != nil {
			return nil, err
		}
		list = append(list, &m)
	}
	return list, rows.Err()
}

// ListMembersByCreator 查询指定用户创建的成员列表（UserView "我的角色" 用）
func (s *SQLManager) ListMembersByCreator(userID int) ([]*entity.Member, error) {
	rows, err := s.DB.Query(
		"SELECT id, name, avatar, genre, preference, created_by, created_at, updated_at FROM member WHERE created_by = ? ORDER BY id ASC",
		userID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []*entity.Member
	for rows.Next() {
		var m entity.Member
		if err := rows.Scan(&m.ID, &m.Name, &m.Avatar, &m.Genre, &m.Preference, &m.CreatedBy, &m.CreatedAt, &m.UpdatedAt); err != nil {
			return nil, err
		}
		list = append(list, &m)
	}
	return list, rows.Err()
}

// CreateMember 创建成员，createdBy 绑定创建者 user.id
func (s *SQLManager) CreateMember(m *entity.Member, createdBy int) error {
	res, err := s.DB.Exec(
		"INSERT INTO member (name, avatar, genre, preference, created_by) VALUES (?, ?, ?, ?, ?)",
		m.Name, m.Avatar, m.Genre, m.Preference, createdBy,
	)
	if err != nil {
		return err
	}
	id, _ := res.LastInsertId()
	m.ID = int(id)
	m.CreatedBy = createdBy
	return nil
}

// GetMemberByID 按主键查询单个成员（详情页用）
func (s *SQLManager) GetMemberByID(id int) (*entity.Member, error) {
	var m entity.Member
	err := s.DB.QueryRow(
		"SELECT id, name, avatar, genre, preference, created_by, created_at, updated_at FROM member WHERE id = ?",
		id,
	).Scan(&m.ID, &m.Name, &m.Avatar, &m.Genre, &m.Preference, &m.CreatedBy, &m.CreatedAt, &m.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrMemberNotFound
	}
	if err != nil {
		return nil, err
	}
	return &m, nil
}

// UpdateMember 更新成员基础信息（仅创建者可调用，handler 层做权限校验）
// 注意：MySQL 在新值与旧值完全相同时 affected_rows 返回 0，
// 因此这里不能把 RowsAffected==0 当作"成员不存在"。
// 成员存在性已由 handler 层的 GetMemberByID 保证，这里只关心 SQL 是否执行成功。
func (s *SQLManager) UpdateMember(m *entity.Member) error {
	_, err := s.DB.Exec(
		"UPDATE member SET name = ?, avatar = ?, genre = ?, preference = ? WHERE id = ?",
		m.Name, m.Avatar, m.Genre, m.Preference, m.ID,
	)
	return err
}

// DeleteMember 删除成员（仅创建者可调用，member_detail 因 ON DELETE CASCADE 自动删除）
func (s *SQLManager) DeleteMember(id int) error {
	res, err := s.DB.Exec("DELETE FROM member WHERE id = ?", id)
	if err != nil {
		return err
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return ErrMemberNotFound
	}
	return nil
}

// ===================== Member Detail DAO =====================

// GetMemberDetail 读取成员详情介绍（不存在返回空 content）
func (s *SQLManager) GetMemberDetail(memberID int) (*entity.MemberDetail, error) {
	var d entity.MemberDetail
	err := s.DB.QueryRow(
		"SELECT member_id, content, updated_at FROM member_detail WHERE member_id = ?",
		memberID,
	).Scan(&d.MemberID, &d.Content, &d.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		// 未写详情时返回空内容，不视为错误
		return &entity.MemberDetail{MemberID: memberID, Content: ""}, nil
	}
	if err != nil {
		return nil, err
	}
	return &d, nil
}

// SaveMemberDetail 保存（不存在则插入，存在则更新）
func (s *SQLManager) SaveMemberDetail(d *entity.MemberDetail) error {
	_, err := s.DB.Exec(
		"INSERT INTO member_detail (member_id, content) VALUES (?, ?) ON DUPLICATE KEY UPDATE content = ?",
		d.MemberID, d.Content, d.Content,
	)
	return err
}
