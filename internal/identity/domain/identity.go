package domain

type AccessLevel int

const (
	AccessLevelAdmin AccessLevel = 0
)

type Identity struct {
	ID           uint
	Name         string
	Email        string
	PasswordHash string
	AccessLevel  AccessLevel
}

func NewIdentity(ID uint, name, email, passwordHash string, accessLevel AccessLevel) *Identity {
	return &Identity{
		ID:           ID,
		Name:         name,
		Email:        email,
		PasswordHash: passwordHash,
		AccessLevel:  accessLevel,
	}
}
