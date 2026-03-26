package config

import (
	"errors"
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/go-yaml/yaml"
)

type ServerConfig struct {
	Host string `yaml:"host"`
	Port int    `yaml:"port"`
}

type DatabaseConfig struct {
	Host     string `yaml:"host"`
	Port     int    `yaml:"port"`
	User     string `yaml:"user"`
	Password string `yaml:"password"`
	DBName   string `yaml:"dbname"`
	SSLMode  string `yaml:"sslmode"`
}

type JWTConfig struct {
	AccessSecret  string `yaml:"access_secret"`
	RefreshSecret string `yaml:"refresh_secret"`
	AccessExpiry  int    `yaml:"access_expiry"`
	RefreshExpiry int    `yaml:"refresh_expiry"`
}

type SMTPConfig struct {
	Host     string `yaml:"host"`
	Port     int    `yaml:"port"`
	Username string `yaml:"username"`
	Password string `yaml:"password"`
	From     string `yaml:"from"`
}

type LogConfig struct {
	Level string `yaml:"level"` // "debug", "info", "warn", "error" — overrides environment default
}

// CORSConfig holds CORS settings (configurable via YAML or env)
type CORSConfig struct {
	AllowedOrigins string `yaml:"allowed_origins"` // Comma-separated list, e.g. "http://localhost:5173,http://localhost:3000"
}

// AppConfig holds all application configuration
type AppConfig struct {
	Environment string           `yaml:"environment"`
	Server      ServerConfig     `yaml:"server"`
	Database    DatabaseConfig   `yaml:"database"`
	JWT         JWTConfig        `yaml:"jwt"`
	SMTP        SMTPConfig       `yaml:"smtp"`
	Cloudinary  CloudinaryConfig `yaml:"cloudinary"`
	Log         LogConfig        `yaml:"log"`
	CORS        CORSConfig       `yaml:"cors"`
	BaseURL     string           `yaml:"base_url"` // For email links (verify, reset), e.g. "http://localhost:8080"
}

type CloudinaryConfig struct {
	CloudName string `yaml:"cloud_name"`
	APIKey    string `yaml:"api_key"`
	APISecret string `yaml:"api_secret"`
}

func LoadConfig(path string) (*AppConfig, error) {
	// Allow config path override for Docker (e.g. /app/config/app.yaml)
	if envPath := os.Getenv("APP_CONFIG_PATH"); envPath != "" {
		path = envPath
	}

	cfg := &AppConfig{}

	file, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	if err := yaml.Unmarshal(file, cfg); err != nil {
		return nil, err
	}

	// Environment variable overrides (Docker / production)
	applyEnvOverrides(cfg)

	if err := cfg.validate(); err != nil {
		return nil, err
	}

	log.Println("✅ Config loaded")
	return cfg, nil
}

// applyEnvOverrides applies env vars over config for Docker/production.
// Keeps app.yaml as source of truth for local dev; env vars override when set.
func applyEnvOverrides(cfg *AppConfig) {
	if v := os.Getenv("SERVER_HOST"); v != "" {
		cfg.Server.Host = v
	}
	if v := os.Getenv("SERVER_PORT"); v != "" {
		if p, err := strconv.Atoi(v); err == nil {
			cfg.Server.Port = p
		}
	}
	if v := os.Getenv("DATABASE_HOST"); v != "" {
		cfg.Database.Host = v
	}
	if v := os.Getenv("DATABASE_PORT"); v != "" {
		if p, err := strconv.Atoi(v); err == nil {
			cfg.Database.Port = p
		}
	}
	if v := os.Getenv("DATABASE_USER"); v != "" {
		cfg.Database.User = v
	}
	if v := os.Getenv("DATABASE_PASSWORD"); v != "" {
		cfg.Database.Password = v
	}
	if v := os.Getenv("DATABASE_NAME"); v != "" {
		cfg.Database.DBName = v
	}
	if v := os.Getenv("CORS_ALLOWED_ORIGINS"); v != "" {
		cfg.CORS.AllowedOrigins = v
	}
	if v := os.Getenv("BASE_URL"); v != "" {
		cfg.BaseURL = strings.TrimSuffix(v, "/")
	}
	 if v := os.Getenv("APP_ENV"); v != "" { cfg.Environment = v }

    // JWT secrets
    if v := os.Getenv("JWT_ACCESS_SECRET"); v != "" { cfg.JWT.AccessSecret = v }
    if v := os.Getenv("JWT_REFRESH_SECRET"); v != "" { cfg.JWT.RefreshSecret = v }

    // SMTP
    if v := os.Getenv("SMTP_HOST"); v != "" { cfg.SMTP.Host = v }
    if v := os.Getenv("SMTP_PORT"); v != "" {
        if p, err := strconv.Atoi(v); err == nil { cfg.SMTP.Port = p }
    }
    if v := os.Getenv("SMTP_USERNAME"); v != "" { cfg.SMTP.Username = v }
    if v := os.Getenv("SMTP_PASSWORD"); v != "" { cfg.SMTP.Password = v }
    if v := os.Getenv("SMTP_FROM"); v != "" { cfg.SMTP.From = v }

    // Cloudinary
    if v := os.Getenv("CLOUDINARY_CLOUD_NAME"); v != "" { cfg.Cloudinary.CloudName = v }
    if v := os.Getenv("CLOUDINARY_API_KEY"); v != "" { cfg.Cloudinary.APIKey = v }
    if v := os.Getenv("CLOUDINARY_API_SECRET"); v != "" { cfg.Cloudinary.APISecret = v }

}

func (c *AppConfig) validate() error {

	//Server
	if c.Server.Port <= 0 {
		return errors.New("server port must be greater than 0")
	}

	//Database
	if c.Database.Host == "" || c.Database.User == "" || c.Database.DBName == "" || c.Database.Port <= 0 {
		return errors.New("database host, user, and dbname are required and  port must be greater than 0")
	}

	//JWT
	if c.JWT.AccessSecret == "" || c.JWT.RefreshSecret == "" {
		return errors.New("jwt secret must not be empty")
	}
	if c.JWT.AccessExpiry <= 0 || c.JWT.RefreshExpiry <= 0 {
		return errors.New("jwt expiry must be greater than 0")
	}

	//SMTP
	if c.SMTP.Host != "" && c.SMTP.Port <= 0 {
		return errors.New("smt.port must be greater than 0")
	}

	return nil
}

/*
Config is the part of an application that stores and loads external settings like server port, database credentials,
and JWT secrets from a file instead of hardcoding them, converts those values into structured data the app can use,
so the application can load them at startup and run correctly without hardcoding values.

and allows the same codebase to run in different environments by changing only the configuration.

“Instead of hardcoding them” means not writing fixed values directly inside your source code.
*/
