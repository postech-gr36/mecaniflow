package domain

import "testing"

func TestNewIdentity(t *testing.T) {
	id := uint(1)
	name := "Jane Doe"
	email := "janedoe@email.com"
	passwordHash := "hashedpassword"
	accessLevel := AccessLevelAdmin

	identity := NewIdentity(id, name, email, passwordHash, accessLevel)

	if identity.ID != id {
		t.Errorf("Expected ID: %d, got: %d", id, identity.ID)
	}
	if identity.Name != name {
		t.Errorf("Expected Name: %s, got: %s", name, identity.Name)
	}
	if identity.Email != email {
		t.Errorf("Expected Email: %s, got: %s", email, identity.Email)
	}
	if identity.PasswordHash != passwordHash {
		t.Errorf("Expected PasswordHash: %s, got: %s", passwordHash, identity.PasswordHash)
	}
	if identity.AccessLevel != accessLevel {
		t.Errorf("Expected AccessLevel: %d, got: %d", accessLevel, identity.AccessLevel)
	}
}
