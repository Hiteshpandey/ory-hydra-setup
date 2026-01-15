package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

// Config represents the application configuration
type Config struct {
	Server   ServerConfig   `yaml:"server"`
	Database DatabaseConfig `yaml:"database"`
	Hydra    HydraConfig    `yaml:"hydra"`
	Auth     AuthConfig     `yaml:"auth"`
}

type ServerConfig struct {
	Port string `yaml:"port"`
	Name string `yaml:"name"`
}

type DatabaseConfig struct {
	Host               string `yaml:"host"`
	Port               string `yaml:"port"`
	User               string `yaml:"user"`
	Password           string `yaml:"password"`
	DBName             string `yaml:"dbname"`
	SSLMode            string `yaml:"ssl_mode"`
	Timeout            int    `yaml:"timeout"`
	MaxConnections     int    `yaml:"max_connections"`
	MaxIdleConnections int    `yaml:"max_idle_connections"`
}

type HydraConfig struct {
	PublicURL string `yaml:"public_url"`
	AdminURL  string `yaml:"admin_url"`
}

type AuthConfig struct {
	TokenHookSecret string `yaml:"token_hook_secret"`
	JWTSecret       string `yaml:"jwt_secret"`
}

// Load reads configuration from a YAML file
func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config file: %w", err)
	}

	// Override with environment variables if set
	cfg.overrideWithEnv()

	return &cfg, nil
}

// overrideWithEnv allows environment variables to override config file values
func (c *Config) overrideWithEnv() {
	if v := os.Getenv("SERVER_PORT"); v != "" {
		c.Server.Port = v
	}
	if v := os.Getenv("DB_HOST"); v != "" {
		c.Database.Host = v
	}
	if v := os.Getenv("DB_PORT"); v != "" {
		c.Database.Port = v
	}
	if v := os.Getenv("DB_USER"); v != "" {
		c.Database.User = v
	}
	if v := os.Getenv("DB_PASSWORD"); v != "" {
		c.Database.Password = v
	}
	if v := os.Getenv("DB_NAME"); v != "" {
		c.Database.DBName = v
	}
	if v := os.Getenv("DB_SSLMODE"); v != "" {
		c.Database.SSLMode = v
	}
	if v := os.Getenv("HYDRA_PUBLIC_URL"); v != "" {
		c.Hydra.PublicURL = v
	}
	if v := os.Getenv("HYDRA_ADMIN_URL"); v != "" {
		c.Hydra.AdminURL = v
	}
	if v := os.Getenv("OAUTH2_TOKEN_HOOK_AUTH_CONFIG_VALUE"); v != "" {
		c.Auth.TokenHookSecret = v
	}
}
