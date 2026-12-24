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

	"github.com/postech-gr36/mecaniflow/internal/customer/domain"
)

var errDB = errors.New("db error")

var columns = []string{"id", "created_at", "updated_at", "deleted_at", "name", "document", "phone_number", "email"}

func newRepo(t *testing.T) (*CustomerRepository, sqlmock.Sqlmock) {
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
	return NewCustomerRepository(db), mock
}

func row(id int, name, document string) []driver.Value {
	now := time.Now()
	return []driver.Value{id, now, now, nil, name, document, "11999999999", "teste@email.com"}
}

func TestTableName(t *testing.T) {
	if (CustomerModel{}).TableName() != "customers" {
		t.Error("wrong table name")
	}
}

func TestSave(t *testing.T) {
	repo, mock := newRepo(t)
	mock.ExpectQuery(`INSERT INTO "customers"`).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(10))

	customer := &domain.Customer{Name: "João", Document: "12345678909"}
	if err := repo.Save(customer); err != nil {
		t.Fatal(err)
	}
	if customer.ID != 10 {
		t.Errorf("expected id 10, got %d", customer.ID)
	}
}

func TestSaveError(t *testing.T) {
	repo, mock := newRepo(t)
	mock.ExpectQuery(`INSERT INTO "customers"`).WillReturnError(errDB)

	if err := repo.Save(&domain.Customer{}); !errors.Is(err, errDB) {
		t.Errorf("expected db error, got %v", err)
	}
}

func TestFindByID(t *testing.T) {
	repo, mock := newRepo(t)
	mock.ExpectQuery(`SELECT \* FROM "customers" WHERE "customers"."id" = \$1`).
		WithArgs(1, 1).
		WillReturnRows(sqlmock.NewRows(columns).AddRow(row(1, "João", "12345678909")...))

	customer, err := repo.FindByID(1)
	if err != nil {
		t.Fatal(err)
	}
	if customer.ID != 1 || customer.Name != "João" || customer.Email != "teste@email.com" {
		t.Errorf("unexpected customer: %+v", customer)
	}
}

func TestFindByIDNotFound(t *testing.T) {
	repo, mock := newRepo(t)
	mock.ExpectQuery(`SELECT \* FROM "customers"`).WillReturnRows(sqlmock.NewRows(columns))

	if _, err := repo.FindByID(2); !errors.Is(err, domain.ErrCustomerNotFound) {
		t.Errorf("expected customer not found, got %v", err)
	}
}

func TestFindByDocument(t *testing.T) {
	repo, mock := newRepo(t)
	mock.ExpectQuery(`SELECT \* FROM "customers" WHERE document = \$1`).
		WithArgs("12345678909", 1).
		WillReturnRows(sqlmock.NewRows(columns).AddRow(row(3, "Maria", "12345678909")...))

	customer, err := repo.FindByDocument("12345678909")
	if err != nil {
		t.Fatal(err)
	}
	if customer.ID != 3 || customer.Name != "Maria" {
		t.Errorf("unexpected customer: %+v", customer)
	}
}

func TestFindByDocumentNotFound(t *testing.T) {
	repo, mock := newRepo(t)
	mock.ExpectQuery(`SELECT \* FROM "customers"`).WillReturnRows(sqlmock.NewRows(columns))

	if _, err := repo.FindByDocument("12345678909"); !errors.Is(err, domain.ErrCustomerNotFound) {
		t.Errorf("expected customer not found, got %v", err)
	}
}

func TestFindByIDError(t *testing.T) {
	repo, mock := newRepo(t)
	mock.ExpectQuery(`SELECT \* FROM "customers"`).WillReturnError(errDB)

	if _, err := repo.FindByID(1); !errors.Is(err, errDB) {
		t.Errorf("expected db error, got %v", err)
	}
}

func TestFindByDocumentError(t *testing.T) {
	repo, mock := newRepo(t)
	mock.ExpectQuery(`SELECT \* FROM "customers"`).WillReturnError(errDB)

	if _, err := repo.FindByDocument("123"); !errors.Is(err, errDB) {
		t.Errorf("expected db error, got %v", err)
	}
}

func TestUpdate(t *testing.T) {
	repo, mock := newRepo(t)
	mock.ExpectExec(`UPDATE "customers" SET`).WillReturnResult(sqlmock.NewResult(0, 1))

	if err := repo.Update(&domain.Customer{ID: 1, Name: "João"}); err != nil {
		t.Error(err)
	}
}

func TestUpdateError(t *testing.T) {
	repo, mock := newRepo(t)
	mock.ExpectExec(`UPDATE "customers" SET`).WillReturnError(errDB)

	if err := repo.Update(&domain.Customer{ID: 1}); !errors.Is(err, errDB) {
		t.Errorf("expected db error, got %v", err)
	}
}

func TestDelete(t *testing.T) {
	repo, mock := newRepo(t)
	mock.ExpectExec(`UPDATE "customers" SET "deleted_at"=\$1 WHERE "customers"."id" = \$2`).
		WithArgs(sqlmock.AnyArg(), 1).
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := repo.Delete(1); err != nil {
		t.Error(err)
	}
}

func TestDeleteError(t *testing.T) {
	repo, mock := newRepo(t)
	mock.ExpectExec(`UPDATE "customers" SET "deleted_at"`).WillReturnError(errDB)

	if err := repo.Delete(1); !errors.Is(err, errDB) {
		t.Errorf("expected db error, got %v", err)
	}
}

func TestFindAll(t *testing.T) {
	repo, mock := newRepo(t)
	mock.ExpectQuery(`SELECT \* FROM "customers" WHERE "customers"."deleted_at" IS NULL`).
		WillReturnRows(sqlmock.NewRows(columns).
			AddRow(row(1, "João", "111")...).
			AddRow(row(2, "Maria", "222")...))

	customers, err := repo.FindAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(customers) != 2 || customers[0].Name != "João" || customers[1].Name != "Maria" {
		t.Errorf("unexpected customers: %+v", customers)
	}
}

func TestFindAllError(t *testing.T) {
	repo, mock := newRepo(t)
	mock.ExpectQuery(`SELECT \* FROM "customers"`).WillReturnError(errDB)

	if _, err := repo.FindAll(); !errors.Is(err, errDB) {
		t.Errorf("expected db error, got %v", err)
	}
}
