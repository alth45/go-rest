package usecase

import (
	"os"
	"time"

	"book-api/internal/domain"
	"book-api/pkg/apperror"
	"book-api/pkg/utils"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type authUseCase struct {
	repo domain.UserRepository
}

func NewAuthUseCase(repo domain.UserRepository) domain.AuthUseCase {
	return &authUseCase{repo: repo}
}

func (uc *authUseCase) Register(email, password string) (*domain.User, error) {
	if err := utils.ValidateRegister(email, password); err != nil {
		return nil, err
	}

	existing, _ := uc.repo.FindByEmail(email)
	if existing != nil {
		return nil, apperror.NewConflict("email already registered")
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(password), 12)
	if err != nil {
		return nil, apperror.NewInternal()
	}

	user, err := uc.repo.Create(email, string(hashed))
	if err != nil {
		return nil, apperror.NewInternal()
	}
	return user, nil
}

func (uc *authUseCase) Login(email, password string) (string, error) {
	user, err := uc.repo.FindByEmail(email)
	if err != nil {
		return "", apperror.NewInternal()
	}
	if user == nil {
		return "", apperror.NewUnauthorized("invalid credentials")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return "", apperror.NewUnauthorized("invalid credentials")
	}

	token, err := generateToken(user.ID, user.Email)
	if err != nil {
		return "", apperror.NewInternal()
	}
	return token, nil
}

func generateToken(userID, email string) (string, error) {
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		secret = "dev-secret-change-in-production"
	}

	claims := jwt.MapClaims{
		"sub":   userID,
		"email": email,
		"exp":   time.Now().Add(24 * time.Hour).Unix(),
		"iat":   time.Now().Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(secret))
}
