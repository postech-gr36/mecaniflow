package config

import (
	"os"
	"testing"
)

var keys = []string{"APP_NAME", "PORT", "DB_HOST", "DB_PORT", "DB_USER", "DB_PWD", "DB_NAME", "DB_SSL_MODE", "DB_MAX_IDLE_CONNS", "DB_MAX_OPEN_CONNS", "LOG_LEVEL", "SECRET_HASH", "SECRET_KEY", "DEFAULT_PASSWORD"}

func cleanEnv(t *testing.T) {
	t.Chdir(t.TempDir())
	for _, k := range keys {
		t.Setenv(k, "")
		if err := os.Unsetenv(k); err != nil {
			t.Fatal(err)
		}
	}
}

func TestLoadWithoutEnvFile(t *testing.T) {
	cleanEnv(t)

	t.Setenv("DB_HOST", "postgres")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("expected no error without .env file, got %v", err)
	}
	if cfg.DB.Host != "postgres" {
		t.Errorf("expected DB host from environment, got %q", cfg.DB.Host)
	}
}

func TestLoadInvalidEnvFile(t *testing.T) {
	cleanEnv(t)
	if err := os.WriteFile(".env", []byte("APP_NAME=\"unterminated"), 0o600); err != nil {
		t.Fatal(err)
	}

	if _, err := Load(); err == nil {
		t.Error("expected error with malformed .env file")
	}
}

func TestLoad(t *testing.T) {
	cleanEnv(t)
	env := "APP_NAME=app\nPORT=3990\nDB_HOST=db\nDB_PORT=5433\nDB_USER=user\nDB_PWD=pwd\nDB_NAME=name\nDB_SSL_MODE=require\nDB_MAX_IDLE_CONNS=5\nDB_MAX_OPEN_CONNS=20\nLOG_LEVEL=DEBUG\nSECRET_HASH=secret_hash\nSECRET_KEY=secret_key\nDEFAULT_PASSWORD=password"
	if err := os.WriteFile(".env", []byte(env), 0o600); err != nil {
		t.Fatal(err)
	}

	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}

	expected := Config{
		AppName:         "app",
		Port:            "3990",
		LogLevel:        "DEBUG",
		DB:              DBConfig{Host: "db", Port: "5433", User: "user", Password: "pwd", Name: "name", SSLMode: "require", MaxIdleConns: 5, MaxOpenConns: 20},
		SecretHash:      "secret_hash",
		SecretKey:       "secret_key",
		DefaultPassword: "password",
	}
	if cfg != expected {
		t.Errorf("expected %+v, got %+v", expected, cfg)
	}
}

func TestLoadDefaults(t *testing.T) {
	cleanEnv(t)
	if err := os.WriteFile(".env", nil, 0o600); err != nil {
		t.Fatal(err)
	}

	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}

	expected := Config{
		AppName:         "mecaniflow",
		Port:            "8080",
		LogLevel:        "INFO",
		DB:              DBConfig{Host: "localhost", Port: "5432", User: "postgres", Name: "mecaniflow", SSLMode: "disable", MaxIdleConns: 2, MaxOpenConns: 10},
		SecretHash:      "default_secret_hash",
		SecretKey:       "default_secret_key",
		DefaultPassword: "default_password",
	}
	if cfg != expected {
		t.Errorf("expected %+v, got %+v", expected, cfg)
	}
}

func TestIntegerInvalidValue(t *testing.T) {
	t.Setenv("DB_MAX_IDLE_CONNS", "abc")

	if got := integer("DB_MAX_IDLE_CONNS", 2); got != 2 {
		t.Errorf("expected 2, got %d", got)
	}
}
