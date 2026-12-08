package share

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// Config 持久化到可执行文件旁的 config.json。
// 访问令牌仅保存在内存中，不写入磁盘。
type Config struct {
	Port          int    `json:"port"`
	ShareDir      string `json:"shareDir"`
	AuthEnabled   bool   `json:"authEnabled"`
	UploadEnabled bool   `json:"uploadEnabled"`
}

// DefaultConfig 返回默认配置：端口 18081，共享目录为 exe 同级 localShareData
func DefaultConfig() *Config {
	return &Config{
		Port:          18081,
		ShareDir:      DefaultShareDir(),
		AuthEnabled:   false,
		UploadEnabled: false,
	}
}

// DefaultShareDir 返回 <可执行文件目录>/localShareData
func DefaultShareDir() string {
	exe, err := os.Executable()
	if err != nil {
		abs, _ := filepath.Abs("localShareData")
		return abs
	}
	return filepath.Join(filepath.Dir(exe), "localShareData")
}

func configPath() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return filepath.Abs("config.json")
	}
	return filepath.Join(filepath.Dir(exe), "config.json"), nil
}

// LoadConfig 读取配置；文件不存在或解析失败时返回默认配置
func LoadConfig() *Config {
	cfg := DefaultConfig()
	p, err := configPath()
	if err != nil {
		return cfg
	}
	data, err := os.ReadFile(p)
	if err != nil {
		return cfg
	}
	if err := json.Unmarshal(data, cfg); err != nil {
		return DefaultConfig()
	}
	if cfg.Port <= 0 {
		cfg.Port = 18081
	}
	if cfg.ShareDir == "" {
		cfg.ShareDir = DefaultShareDir()
	}
	return cfg
}

// Save 持久化配置
func (c *Config) Save() error {
	p, err := configPath()
	if err != nil {
		return err
	}
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(p, data, 0o644)
}
