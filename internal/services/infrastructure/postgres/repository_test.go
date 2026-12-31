package postgres

import (
	"database/sql/driver"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	pg "gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"github.com/postech-gr36/mecaniflow/internal/services/domain"
)

var errDB = errors.New("db error")

var columns = []string{"id", "created_at", "updated_at", "deleted_at", "name", "description", "base_price"}

func newRepo(t *testing.T) (*ServiceRepository, sqlmock.Sqlmock) {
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
	return NewServiceRepository(db), mock
}

func row(id int, name, description string, basePrice float64) []driver.Value {
	now := time.Now()
	return []driver.Value{id, now, now, nil, name, description, basePrice}
}

func TestTableName(t *testing.T) {
	if (ServiceModel{}).TableName() != "services" {
		t.Error("wrong table name")
	}
}

func TestSave(t *testing.T) {
	repo, mock := newRepo(t)
	mock.ExpectQuery(`INSERT INTO "services"`).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(10))

	service := &domain.Service{Name: "Test Service", Description: "Test Description", BasePrice: 123}
	if err := repo.Save(service); err != nil {
		t.Fatal(err)
	}
	if service.ID != 10 {
		t.Errorf("expected id 10, got %d", service.ID)
	}
}

func TestSaveError(t *testing.T) {
	repo, mock := newRepo(t)
	mock.ExpectQuery(`INSERT INTO "services"`).WillReturnError(errDB)

	if err := repo.Save(&domain.Service{}); !errors.Is(err, errDB) {
		t.Errorf("expected db error, got %v", err)
	}
}

func TestFindByID(t *testing.T) {
	repo, mock := newRepo(t)
	mock.ExpectQuery(`SELECT \* FROM "services" WHERE "services"."id" = \$1`).
		WithArgs(1, 1).
		WillReturnRows(sqlmock.NewRows(columns).AddRow(row(1, "Test Service", "Test Description", 1500)...))

	service, err := repo.FindByID(1)
	if err != nil {
		t.Fatal(err)
	}
	if service.ID != 1 || service.Name != "Test Service" || service.Description != "Test Description" {
		t.Errorf("unexpected service: %+v", service)
	}
}

func TestFindByIDNotFound(t *testing.T) {
	repo, mock := newRepo(t)
	mock.ExpectQuery(`SELECT \* FROM "services"`).WillReturnRows(sqlmock.NewRows(columns))

	if _, err := repo.FindByID(2); !errors.Is(err, domain.ErrServiceNotFound) {
		t.Errorf("expected service not found, got %v", err)
	}
}

func TestFindByIDError(t *testing.T) {
	repo, mock := newRepo(t)
	mock.ExpectQuery(`SELECT \* FROM "services"`).WillReturnError(errDB)

	if _, err := repo.FindByID(1); !errors.Is(err, errDB) {
		t.Errorf("expected db error, got %v", err)
	}
}

func TestFindByDocumentError(t *testing.T) {
	repo, mock := newRepo(t)
	mock.ExpectQuery(`SELECT \* FROM "services"`).WillReturnError(errDB)

	if _, err := repo.FindByDocument("123"); !errors.Is(err, errDB) {
		t.Errorf("expected db error, got %v", err)
	}
}

func TestUpdate(t *testing.T) {
	repo, mock := newRepo(t)
	mock.ExpectExec(`UPDATE "services" SET`).WillReturnResult(sqlmock.NewResult(0, 1))

	if err := repo.Update(&domain.Service{ID: 1, Name: "Test Service"}); err != nil {
		t.Error(err)
	}
}

func TestUpdateError(t *testing.T) {
	repo, mock := newRepo(t)
	mock.ExpectExec(`UPDATE "services" SET`).WillReturnError(errDB)

	if err := repo.Update(&domain.Service{ID: 1}); !errors.Is(err, errDB) {
		t.Errorf("expected db error, got %v", err)
	}
}

func TestDelete(t *testing.T) {
	repo, mock := newRepo(t)
	mock.ExpectExec(`UPDATE "services" SET "deleted_at"=\$1 WHERE "services"."id" = \$2`).
		WithArgs(sqlmock.AnyArg(), 1).
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := repo.Delete(1); err != nil {
		t.Error(err)
	}
}

func TestDeleteError(t *testing.T) {
	repo, mock := newRepo(t)
	mock.ExpectExec(`UPDATE "services" SET "deleted_at"`).WillReturnError(errDB)

	if err := repo.Delete(1); !errors.Is(err, errDB) {
		t.Errorf("expected db error, got %v", err)
	}
}

func TestFindAll(t *testing.T) {
	repo, mock := newRepo(t)
	mock.ExpectQuery(`SELECT \* FROM "services" WHERE "services"."deleted_at" IS NULL`).
		WillReturnRows(sqlmock.NewRows(columns).
			AddRow(row(1, "Test Service 1", "Test Description 1", 1500)...).
			AddRow(row(2, "Test Service 2", "Test Description 2", 2000)...))

	services, err := repo.FindAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(services) != 2 || services[0].Name != "Test Service 1" || services[1].Name != "Test Service 2" {
		t.Errorf("unexpected services: %+v", services)
	}
}

func TestFindAllError(t *testing.T) {
	repo, mock := newRepo(t)
	mock.ExpectQuery(`SELECT \* FROM "services"`).WillReturnError(errDB)

	if _, err := repo.FindAll(); !errors.Is(err, errDB) {
		t.Errorf("expected db error, got %v", err)
	}
}
