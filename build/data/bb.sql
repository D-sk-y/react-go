CREATE TABLE IF NOT EXISTS user (
	id INT PRIMARY KEY AUTO_INCREMENT,
	name VARCHAR(255) UNIQUE,
	password VARCHAR(255),
	email VARBINARY(255),          -- AES-GCM 密文（二进制）
	email_hash CHAR(64) UNIQUE,    -- HMAC-SHA256，用于等值查询/唯一约束
	created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
	updated_at DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS refresh_tokens (
  id BIGINT AUTO_INCREMENT PRIMARY KEY,
  user_id INT NOT NULL,
  token_hash CHAR(64) NOT NULL UNIQUE,   -- 存 SHA-256 哈希，绝不存明文
  expires_at DATETIME NOT NULL,
  created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
  revoked TINYINT(1) DEFAULT 0,          -- 1=已吊销（登出/换新后旧token作废）
  INDEX idx_user (user_id),
  INDEX idx_expires (expires_at)
);

CREATE TABLE IF NOT EXISTS member (
  id INT PRIMARY KEY AUTO_INCREMENT,
  name VARCHAR(255) NOT NULL,
  avatar VARCHAR(512) DEFAULT '',   -- 头像 URL
  genre VARCHAR(64) DEFAULT '',     -- 流派
  preference VARCHAR(255) DEFAULT '', -- 喜好
  created_by INT NOT NULL,           -- 创建者 user.id，只有创建者可修改
  created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
  updated_at DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  INDEX idx_created_by (created_by)
);

CREATE TABLE IF NOT EXISTS member_detail (
  member_id INT PRIMARY KEY,
  content TEXT,                     -- 详情介绍（长文本）
  updated_at DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  CONSTRAINT fk_member_detail FOREIGN KEY (member_id) REFERENCES member(id) ON DELETE CASCADE
);
