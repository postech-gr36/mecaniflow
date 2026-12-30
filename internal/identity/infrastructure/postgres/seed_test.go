package infrastructure

import (
	"database/sql/driver"
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/tailscale/golang-x-crypto/bcrypt"

	"github.com/postech-gr36/mecaniflow/internal/identity/domain"
)

type bcryptOf string

func (p bcryptOf) Match(v driver.Value) bool {
	hash, ok := v.(string)
	return ok && bcrypt.CompareHashAndPassword([]byte(hash), []byte(p)) == nil
}

const insertIdentity = `INSERT INTO "identities" .* ON CONFLICT \("email"\) DO NOTHING RETURNING "id"`

func TestSeedCreatesIdentity(t *testing.T) {
	repo, mock := newRepo(t)
	mock.ExpectQuery(insertIdentity).
		WithArgs(sqlmock.AnyArg(), sqlmock.AnyArg(), nil, "Admin", "admin@mecaniflow.com", bcryptOf("s3cret"), domain.AccessLevelAdmin).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1))

	created, err := Seed(repo.db, "Admin", " Admin@MecaniFlow.com ", "s3cret", domain.AccessLevelAdmin)
	if err != nil {
		t.Fatal(err)
	}
	if !created {
		t.Error("expected identity to be created")
	}
}

func TestSeedKeepsExistingIdentity(t *testing.T) {
	repo, mock := newRepo(t)
	mock.ExpectQuery(insertIdentity).WillReturnRows(sqlmock.NewRows([]string{"id"}))

	created, err := Seed(repo.db, "Admin", "admin@mecaniflow.com", "s3cret", domain.AccessLevelAdmin)
	if err != nil {
		t.Fatal(err)
	}
	if created {
		t.Error("expected existing identity to be kept")
	}
}

func TestSeedError(t *testing.T) {
	errDB := errors.New("db error")
	repo, mock := newRepo(t)
	mock.ExpectQuery(insertIdentity).WillReturnError(errDB)

	if _, err := Seed(repo.db, "Admin", "admin@mecaniflow.com", "s3cret", domain.AccessLevelAdmin); !errors.Is(err, errDB) {
		t.Errorf("expected db error, got %v", err)
	}
}

func TestSeedPasswordTooLong(t *testing.T) {
	repo, _ := newRepo(t)
	long := string(make([]byte, 73)) // bcrypt rejects passwords over 72 bytes

	if _, err := Seed(repo.db, "Admin", "admin@mecaniflow.com", long, domain.AccessLevelAdmin); err == nil {
		t.Error("expected error for password over 72 bytes")
	}
}
