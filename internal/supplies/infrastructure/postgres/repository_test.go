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

	"github.com/postech-gr36/mecaniflow/internal/supplies/domain"
)

var errDB = errors.New("db error")

var columns = []string{"id", "created_at", "updated_at", "deleted_at", "name", "description", "price", "quantity_in_stock", "min_quantity"}

func newRepo(t *testing.T) (*SupplyRepository, sqlmock.Sqlmock) {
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
	return NewSupplyRepository(db), mock
}

func row(id int, name, description string) []driver.Value {
	now := time.Now()
	return []driver.Value{id, now, now, nil, name, description, 19.99, 40, 10}
}

func TestTableName(t *testing.T) {
	if (SupplyModel{}).TableName() != "supplies" {
		t.Error("wrong table name")
	}
}

func TestSave(t *testing.T) {
	repo, mock := newRepo(t)
	mock.ExpectQuery(`INSERT INTO "supplies"`).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(10))

	supply := &domain.Supply{Name: "<supply 10>", Description: "<supply 10 description>"}
	if err := repo.Save(supply); err != nil {
		t.Fatal(err)
	}
	if supply.ID != 10 {
		t.Errorf("expected id 10, got %d", supply.ID)
	}
}

func TestSaveError(t *testing.T) {
	repo, mock := newRepo(t)
	mock.ExpectQuery(`INSERT INTO "supplies"`).WillReturnError(errDB)

	if err := repo.Save(&domain.Supply{}); !errors.Is(err, errDB) {
		t.Errorf("expected db error, got %v", err)
	}
}

func TestFindByID(t *testing.T) {
	repo, mock := newRepo(t)
	mock.ExpectQuery(`SELECT \* FROM "supplies" WHERE "supplies"."id" = \$1`).
		WithArgs(1, 1).
		WillReturnRows(sqlmock.NewRows(columns).AddRow(row(1, "<supply 1>", "<supply 1 description>")...))

	supply, err := repo.FindByID(1)
	if err != nil {
		t.Fatal(err)
	}
	if supply.ID != 1 || supply.Name != "<supply 1>" || supply.Description != "<supply 1 description>" {
		t.Errorf("unexpected supply: %+v", supply)
	}
}

func TestFindByIDNotFound(t *testing.T) {
	repo, mock := newRepo(t)
	mock.ExpectQuery(`SELECT \* FROM "supplies"`).WillReturnRows(sqlmock.NewRows(columns))

	if _, err := repo.FindByID(2); !errors.Is(err, domain.ErrSupplyNotFound) {
		t.Errorf("expected supply not found, got %v", err)
	}
}

func TestFindByIDError(t *testing.T) {
	repo, mock := newRepo(t)
	mock.ExpectQuery(`SELECT \* FROM "supplies"`).WillReturnError(errDB)

	if _, err := repo.FindByID(1); !errors.Is(err, errDB) {
		t.Errorf("expected db error, got %v", err)
	}
}

func TestUpdate(t *testing.T) {
	repo, mock := newRepo(t)
	mock.ExpectExec(`UPDATE "supplies" SET`).WillReturnResult(sqlmock.NewResult(0, 1))

	if err := repo.Update(&domain.Supply{ID: 1, Name: "<supply 1>", Description: "<supply 1 description 2>"}); err != nil {
		t.Error(err)
	}
}

func TestUpdateError(t *testing.T) {
	repo, mock := newRepo(t)
	mock.ExpectExec(`UPDATE "supplies" SET`).WillReturnError(errDB)

	if err := repo.Update(&domain.Supply{ID: 1}); !errors.Is(err, errDB) {
		t.Errorf("expected db error, got %v", err)
	}
}

func TestDelete(t *testing.T) {
	repo, mock := newRepo(t)
	mock.ExpectExec(`UPDATE "supplies" SET "deleted_at"=\$1 WHERE "supplies"."id" = \$2`).
		WithArgs(sqlmock.AnyArg(), 1).
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := repo.Delete(1); err != nil {
		t.Error(err)
	}
}

func TestDeleteError(t *testing.T) {
	repo, mock := newRepo(t)
	mock.ExpectExec(`UPDATE "supplies" SET "deleted_at"`).WillReturnError(errDB)

	if err := repo.Delete(1); !errors.Is(err, errDB) {
		t.Errorf("expected db error, got %v", err)
	}
}

func TestFindAll(t *testing.T) {
	repo, mock := newRepo(t)
	mock.ExpectQuery(`SELECT \* FROM "supplies" WHERE "supplies"."deleted_at" IS NULL`).
		WillReturnRows(sqlmock.NewRows(columns).
			AddRow(row(1, "<supply 6>", "<supply 6 description>")...).
			AddRow(row(2, "<supply 7>", "<supply 7 description>")...))

	supplies, err := repo.FindAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(supplies) != 2 || supplies[0].Name != "<supply 6>" || supplies[1].Name != "<supply 7>" {
		t.Errorf("unexpected supplies: %+v", supplies)
	}
}

func TestFindAllError(t *testing.T) {
	repo, mock := newRepo(t)
	mock.ExpectQuery(`SELECT \* FROM "supplies"`).WillReturnError(errDB)

	if _, err := repo.FindAll(); !errors.Is(err, errDB) {
		t.Errorf("expected db error, got %v", err)
	}
}
