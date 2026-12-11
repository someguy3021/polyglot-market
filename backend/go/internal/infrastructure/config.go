// Package infrastructure — адаптеры: PostgreSQL (pgx), JWT, bcrypt, S3/MinIO, превью.
// Конфиг читается из окружения с дефолтами корневого .env (как application.yml у spring4):
// схему БД не трогаем — только общие миграции (ADR-002).
package infrastructure

import (
	"os"
	"strconv"
)

// Config — конфиг локальной демо-среды.
type Config struct {
	Port string

	DBHost     string
	DBPort     string
	DBDatabase string
	DBUsername string
	DBPassword string

	JWTSecret string

	S3Endpoint  string
	S3Bucket    string
	S3AccessKey string
	S3SecretKey string
	S3URLBase   string
}

// Load — значения по умолчанию повторяют корневой .env (ADR-001/008, локальный стек).
func Load() Config {
	return Config{
		Port: envOr("PORT", "8040"),

		DBHost:     envOr("DB_HOST", "127.0.0.1"),
		DBPort:     envOr("DB_PORT", "5432"),
		DBDatabase: envOr("DB_DATABASE", "polyglot"),
		DBUsername: envOr("DB_USERNAME", "polyglot"),
		DBPassword: envOr("DB_PASSWORD", "secret"),

		JWTSecret: envOr("JWT_SECRET", "dev-only-secret-change-me-0123456789-abcdef-secret-change-me"),

		S3Endpoint:  envOr("S3_ENDPOINT", "http://127.0.0.1:9002"),
		S3Bucket:    envOr("S3_BUCKET", "products"),
		S3AccessKey: envOr("S3_ACCESS_KEY", "minioadmin"),
		S3SecretKey: envOr("S3_SECRET_KEY", "minioadmin"),
		S3URLBase:   envOr("S3_URL_BASE", ""),
	}
}

// PublicURLBase — база публичных URL картинок: S3_URL_BASE или endpoint/bucket
// (в k8s-стенде pod пишет в service, браузер читает через проброс — паритет NestJS/Spring).
func (c Config) PublicURLBase() string {
	base := c.S3URLBase
	if base == "" {
		base = c.S3Endpoint + "/" + c.S3Bucket
	}
	for len(base) > 0 && base[len(base)-1] == '/' {
		base = base[:len(base)-1]
	}
	return base
}

// PostgresDSN — строка подключения к общей PostgreSQL.
func (c Config) PostgresDSN() string {
	return "postgres://" + c.DBUsername + ":" + c.DBPassword +
		"@" + c.DBHost + ":" + c.DBPort + "/" + c.DBDatabase
}

func envOr(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return fallback
}

func envInt(key string, fallback int) int {
	if v, ok := os.LookupEnv(key); ok {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return fallback
}
