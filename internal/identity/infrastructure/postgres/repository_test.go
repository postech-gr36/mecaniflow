package infrastructure

import (
	"database/sql/driver"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/postech-gr36/mecaniflow/internal/identity/domain"
	pg "gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var columns = []string{"id", "name", "email", "password_hash", "access_level", "created_at", "updated_at", "deleted_at"}

func newRepo(t *testing.T) (*IdentityRepository, sqlmock.Sqlmock) {
	sqlDB, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Error(err)
		}
		_ = sqlDB.Close()
	})

	db, err := gorm.Open(pg.New(pg.Config{Conn: sqlDB}), &gorm.Config{
		SkipDefaultTransaction: true,
		Logger:                 logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatal(err)
	}
	return NewIdentityRepository(db), mock
}

func row(id int, name, document, email string) []driver.Value {
	now := time.Now()
	return []driver.Value{id, now, now, nil, name, document, "11999999999", email}
}

func TestTableName(t *testing.T) {
	if (IdentityModel{}).TableName() != "identities" {
		t.Error("wrong table name")
	}
}

func TestFindByEmail(t *testing.T) {
	repo, mock := newRepo(t)
	mock.ExpectQuery(`SELECT \* FROM "identities" WHERE "identities"."email" = \$1`).
		WithArgs("teste@email.com").
		WillReturnRows(sqlmock.NewRows(columns).AddRow(row(1, "João", "12345678909", "teste@email.com")...))

	identity, err := repo.FindByEmail("teste@email.com")
	if err != nil {
		t.Fatal(err)
	}
	if identity.ID != 1 || identity.Name != "João" || identity.Email != "teste@email.com" {
		t.Errorf("unexpected identity: %+v", identity)
	}
}

func TestFindByEmailNotFound(t *testing.T) {
	repo, mock := newRepo(t)
	mock.ExpectQuery(`SELECT \* FROM "identities" WHERE "identities"."email" = \$1`).
		WithArgs("teste@email.com").
		WillReturnRows(sqlmock.NewRows(columns))

	if _, err := repo.FindByEmail("teste@email.com"); !errors.Is(err, domain.ErrUserNotFound) {
		t.Errorf("expected identity not found, got %v", err)
	}
}
