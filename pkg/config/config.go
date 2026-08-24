package config

import (
	"os"
	"path/filepath"

	"go.yaml.in/yaml/v3"
)

type Config struct {
	SQL struct {
		Driver   string `yaml:"driver"`
		Host     string `yaml:"host"`
		Port     int    `yaml:"port"`
		User     string `yaml:"user"`
		Password string `yaml:"password"`
		Name     string `yaml:"name"`
	}
	// Secret 用于对称加密敏感字段（如 email）的密钥，必须 32 字节
	Secret string `yaml:"secret"`
	// JWT 签发与 refresh token 配置
	JWT struct {
		AccessTTL  string `yaml:"access_ttl"`  // 如 "15m"
		RefreshTTL string `yaml:"refresh_ttl"` // 如 "168h"（7 天）
	}
}

func NewConfig() *Config {
	execPath, err := os.Executable()
	if err != nil {
		panic(err)
	}
	// exe 在 build/bin/ 下，配置在 build/conf/ 下（与 bin 平级）
	configPath := filepath.Join(filepath.Dir(execPath), "..", "conf", "config.yaml")
	data, err := os.ReadFile(configPath)
	if err != nil {
		panic(err)
	}
	var config Config
	if err := yaml.Unmarshal(data, &config); err != nil {
		panic(err)
	}

	return &config
}
