package domain

type User struct {
	ID       string `json:"id"`
	Email    string `json:"email"`
	Password string `json:"-"`
}

type UserRepository interface {
	FindByEmail(email string) (*User, error)
	Create(email, hashedPassword string) (*User, error)
}

type AuthUseCase interface {
	Register(email, password string) (*User, error)
	Login(email, password string) (token string, err error)
}
