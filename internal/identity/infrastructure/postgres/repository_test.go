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

func row(id int, name, email string) []driver.Value {
	now := time.Now()
	return []driver.Value{id, name, email, "hashed-password", int(domain.AccessLevelAdmin), now, now, nil}
}

const findByEmailQuery = `SELECT \* FROM "identities" WHERE email = \$1 AND "identities"."deleted_at" IS NULL ORDER BY "identities"."id" LIMIT \$2`

func TestTableName(t *testing.T) {
	if (IdentityModel{}).TableName() != "identities" {
		t.Error("wrong table name")
	}
}

func TestFindByEmail(t *testing.T) {
	repo, mock := newRepo(t)
	mock.ExpectQuery(findByEmailQuery).
		WithArgs("teste@email.com", 1).
		WillReturnRows(sqlmock.NewRows(columns).AddRow(row(1, "João", "teste@email.com")...))

	identity, err := repo.FindByEmail("teste@email.com")
	if err != nil {
		t.Fatal(err)
	}
	if identity.ID != 1 || identity.Name != "João" || identity.Email != "teste@email.com" ||
		identity.PasswordHash != "hashed-password" || identity.AccessLevel != domain.AccessLevelAdmin {
		t.Errorf("unexpected identity: %+v", identity)
	}
}

func TestFindByEmailNotFound(t *testing.T) {
	repo, mock := newRepo(t)
	mock.ExpectQuery(findByEmailQuery).
		WithArgs("teste@email.com", 1).
		WillReturnRows(sqlmock.NewRows(columns))

	if _, err := repo.FindByEmail("teste@email.com"); !errors.Is(err, domain.ErrUserNotFound) {
		t.Errorf("expected identity not found, got %v", err)
	}
}

func TestFindByEmailError(t *testing.T) {
	errDB := errors.New("db error")
	repo, mock := newRepo(t)
	mock.ExpectQuery(findByEmailQuery).
		WithArgs("teste@email.com", 1).
		WillReturnError(errDB)

	if _, err := repo.FindByEmail("teste@email.com"); !errors.Is(err, errDB) {
		t.Errorf("expected db error, got %v", err)
	}
}
