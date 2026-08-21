package worker

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

type SQLManager struct {
	DB  *sql.DB
	mu  sync.Mutex
	ctx context.Context
}

func NewSQLManager(db *sql.DB) *SQLManager {
	return &SQLManager{DB: db}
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
