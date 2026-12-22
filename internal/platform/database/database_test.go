package database

import (
	"testing"

	"github.com/postech-gr36/mecaniflow/internal/platform/config"
)

func TestConnectInvalidDatabase(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("expected panic")
		}
	}()

	_, _ = Connect(config.DBConfig{Host: "127.0.0.1", Port: "1", User: "user", Password: "pwd", Name: "db", SSLMode: "disable"})
}
