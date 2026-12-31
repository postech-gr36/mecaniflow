package domain

type IdentityRepository interface {
	FindByEmail(email string) (*Identity, error)
}
