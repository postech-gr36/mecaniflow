package database

import (
	"testing"

	"github.com/postech-gr36/mecaniflow/internal/platform/config"
)

func TestConnectInvalidDatabase(t *testing.T) {
	db, err := Connect(config.DBConfig{Host: "127.0.0.1", Port: "1", User: "user", Password: "pwd", Name: "db", SSLMode: "disable"})
	if err == nil {
		t.Error("expected error")
	}
	if db != nil {
		t.Error("expected nil db")
	}
}
