package config

import (
	"time"
)

type Config struct {
	Server   ServerConfig   `yaml:"server"`
	Sandbox  SandboxConfig  `yaml:"sandbox"`
	Security SecurityConfig `yaml:"security"`
}

type ServerConfig struct {
	Port         int           `yaml:"port"`
	ReadTimeout  time.Duration `yaml:"read_timeout"`
	WriteTimeout time.Duration `yaml:"write_timeout"`
	EnableCORS   bool          `yaml:"enable_cors"`
}

type SandboxConfig struct {
	Endpoint       string        `yaml:"endpoint"`
	APIKey         string        `yaml:"api_key"`
	ConnectTimeout time.Duration `yaml:"connect_timeout"`
	ReadTimeout    time.Duration `yaml:"read_timeout"`
	WriteTimeout   time.Duration `yaml:"write_timeout"`
	EnableNetwork  bool          `yaml:"enable_network"`
	MaxRetries     int           `yaml:"max_retries"`
}

type SecurityConfig struct {
	APIKeys []string `yaml:"api_keys"` // 允许的 API 密钥列表
}

func DefaultConfig() *Config {
	return &Config{
		Server: ServerConfig{
			Port:         8080,
			ReadTimeout:  30 * time.Second,
			WriteTimeout: 30 * time.Second,
			EnableCORS:   true,
		},
		Sandbox: SandboxConfig{
			Endpoint:       "https://xai.digiwincloud.com.cn/v1/sandbox/run",
			APIKey:         "xai-sandbox",
			ConnectTimeout: 10 * time.Second,
			ReadTimeout:    30 * time.Second,
			WriteTimeout:   10 * time.Second,
			EnableNetwork:  true,
			MaxRetries:     3,
		},
		Security: SecurityConfig{
			APIKeys: []string{"default-api-key"},
		},
	}
}
