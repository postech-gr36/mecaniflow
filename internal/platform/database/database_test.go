package database

import (
	"errors"
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/postech-gr36/mecaniflow/internal/platform/config"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func TestConnectInvalidDatabase(t *testing.T) {
	db, err := Connect(config.DBConfig{Host: "127.0.0.1", Port: "1", User: "user", Password: "pwd", Name: "db", SSLMode: "disable"})
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "open database") {
		t.Errorf("expected open database error, got %v", err)
	}
	if db != nil {
		t.Error("expected nil db")
	}
}

func TestDSN(t *testing.T) {
	tests := []struct {
		name string
		cfg  config.DBConfig
		want string
	}{
		{
			name: "all fields",
			cfg:  config.DBConfig{Host: "localhost", Port: "5432", User: "postgres", Password: "secret", Name: "mecaniflow", SSLMode: "disable"},
			want: "postgres://postgres:secret@localhost:5432/mecaniflow?sslmode=disable",
		},
		{
			name: "require ssl",
			cfg:  config.DBConfig{Host: "db", Port: "5433", User: "user", Password: "pwd", Name: "name", SSLMode: "require"},
			want: "postgres://user:pwd@db:5433/name?sslmode=require",
		},
		{
			name: "empty password",
			cfg:  config.DBConfig{Host: "h", Port: "1", User: "u", Name: "n", SSLMode: "disable"},
			want: "postgres://u:@h:1/n?sslmode=disable",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := dsn(tt.cfg); got != tt.want {
				t.Errorf("dsn() = %q, want %q", got, tt.want)
			}
		})
	}
}

func newMock(t *testing.T) (gorm.Dialector, sqlmock.Sqlmock) {
	t.Helper()
	sqlDB, mock, err := sqlmock.New(sqlmock.MonitorPingsOption(true))
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })
	return postgres.New(postgres.Config{Conn: sqlDB}), mock
}

func TestOpenSuccess(t *testing.T) {
	dialector, mock := newMock(t)
	mock.ExpectPing() // automatic ping done by gorm.Open
	mock.ExpectPing() // explicit ping done by open

	db, err := open(dialector, config.DBConfig{MaxIdleConns: 3, MaxOpenConns: 7})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if db == nil {
		t.Fatal("expected db")
	}

	sqlDB, err := db.DB()
	if err != nil {
		t.Fatalf("db.DB: %v", err)
	}
	if got := sqlDB.Stats().MaxOpenConnections; got != 7 {
		t.Errorf("MaxOpenConnections = %d, want 7", got)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestOpenGormOpenError(t *testing.T) {
	dialector, mock := newMock(t)
	mock.ExpectPing().WillReturnError(errors.New("connection refused"))

	db, err := open(dialector, config.DBConfig{})
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "open database") {
		t.Errorf("expected open database error, got %v", err)
	}
	if db != nil {
		t.Error("expected nil db")
	}
}

func TestOpenPingError(t *testing.T) {
	dialector, mock := newMock(t)
	mock.ExpectPing()
	mock.ExpectPing().WillReturnError(errors.New("ping failed"))

	db, err := open(dialector, config.DBConfig{})
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "ping database") {
		t.Errorf("expected ping database error, got %v", err)
	}
	if db != nil {
		t.Error("expected nil db")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

type fakeConnPool struct{ gorm.ConnPool }

type noSQLDialector struct{ postgres.Dialector }

func (noSQLDialector) Initialize(db *gorm.DB) error {
	db.ConnPool = fakeConnPool{}
	return nil
}

func TestOpenGetConnectionError(t *testing.T) {
	db, err := open(noSQLDialector{}, config.DBConfig{})
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "get database connection") {
		t.Errorf("expected get database connection error, got %v", err)
	}
	if db != nil {
		t.Error("expected nil db")
	}
}
