package config

import (
	"os"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Server     ServerConfig     `yaml:"server"`
	Encryption EncryptionConfig `yaml:"encryption"`
	Seal       SealConfig       `yaml:"seal"`
	Storage    StorageConfig    `yaml:"storage"`
	Auth       AuthConfig       `yaml:"auth"`
	Security   SecurityConfig   `yaml:"security"`
}

type ServerConfig struct {
	Port int  `yaml:"port"`
	TLS  bool `yaml:"tls"`
}

type EncryptionConfig struct {
	Primary      string `yaml:"primary"`
	Secondary    string `yaml:"secondary"`
	CustomCipher bool   `yaml:"custom_cipher"`
}

type SealConfig struct {
	Threshold   int `yaml:"threshold"`
	TotalShares int `yaml:"total_shares"`
}

type StorageConfig struct {
	Driver              string `yaml:"driver"`
	EncryptionKeySource string `yaml:"encryption_key_source"`
	DSN                 string `yaml:"dsn"`
}

type AuthConfig struct {
	Steps      int    `yaml:"steps"`
	SessionTTL string `yaml:"session_ttl"`
	AutoLogout string `yaml:"auto_logout"`
}

type SecurityConfig struct {
	VPNRequired           bool   `yaml:"vpn_required"`
	LogUserActivity       bool   `yaml:"log_user_activity"`
	AutoVanishDefaultTTL  string `yaml:"auto_vanish_default_ttl"`
}

func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	cfg := &Config{}
	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, err
	}

	return cfg, nil
}
