package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

const defaultJWTSecret = "ganti-dengan-string-acak-panjang"

type Config struct {
	AppEnv string
	Port   string

	DBDriver   string
	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string
	DBSSLMode  string

	JWTSecret       string
	JWTExpiresHours int

	CORSOrigins []string

	SeedAdminEmail    string
	SeedAdminPassword string
}

func (c *Config) IsProduction() bool { return c.AppEnv == "production" }

func Load() (*Config, error) {
	// .env opsional (di hosting memakai environment variable langsung).
	_ = godotenv.Load()

	cfg := &Config{
		AppEnv:            getEnv("APP_ENV", "development"),
		Port:              getEnv("PORT", "8080"),
		DBDriver:          strings.ToLower(getEnv("DB_DRIVER", "mysql")),
		DBHost:            getEnv("DB_HOST", "localhost"),
		DBPort:            getEnv("DB_PORT", ""),
		DBUser:            getEnv("DB_USER", ""),
		DBPassword:        getEnv("DB_PASSWORD", ""),
		DBName:            getEnv("DB_NAME", "labbooking"),
		DBSSLMode:         getEnv("DB_SSLMODE", "disable"),
		JWTSecret:         getEnv("JWT_SECRET", ""),
		SeedAdminEmail:    getEnv("SEED_ADMIN_EMAIL", ""),
		SeedAdminPassword: getEnv("SEED_ADMIN_PASSWORD", ""),
	}

	switch cfg.DBDriver {
	case "postgres":
		if cfg.DBPort == "" {
			cfg.DBPort = "5432"
		}
	case "mysql":
		if cfg.DBPort == "" {
			cfg.DBPort = "3306"
		}
	default:
		return nil, fmt.Errorf("DB_DRIVER tidak dikenal: %q (gunakan mysql atau postgres)", cfg.DBDriver)
	}

	hours, err := strconv.Atoi(getEnv("JWT_EXPIRES_HOURS", "24"))
	if err != nil || hours < 1 {
		return nil, errors.New("JWT_EXPIRES_HOURS harus berupa angka positif")
	}
	cfg.JWTExpiresHours = hours

	for _, o := range strings.Split(getEnv("CORS_ORIGIN", "http://localhost:5500"), ",") {
		o = strings.TrimRight(strings.TrimSpace(o), "/")
		if o != "" {
			cfg.CORSOrigins = append(cfg.CORSOrigins, o)
		}
	}

	if cfg.JWTSecret == "" {
		return nil, errors.New("JWT_SECRET wajib diisi")
	}
	if cfg.IsProduction() && (len(cfg.JWTSecret) < 32 || cfg.JWTSecret == defaultJWTSecret) {
		return nil, errors.New("JWT_SECRET produksi harus acak dan minimal 32 karakter")
	}

	return cfg, nil
}

func getEnv(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return fallback
}