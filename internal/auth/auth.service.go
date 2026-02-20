package auth

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type Service struct {
	Repo *Repository

	JWTSecret string
}

func NewService(repo *Repository, JWTSecret string) *Service {
	return &Service{Repo: repo, JWTSecret: JWTSecret}
}

func (s *Service) Register(name, email, password string) error {
	hashed, err := bcrypt.GenerateFromPassword([]byte(password), 12)
	if err != nil {
		return err
	}
	user := &User{
		Name:     name,
		Email:    email,
		Password: string(hashed),
		Role:     RoleUser,
	}
	return s.Repo.Create(user)
}

func (s *Service) Login(email, password string) (string, string, error) {
	user, err := s.Repo.FindByEmail(email)
	if err != nil {
		return "", "", errors.New("worng email or password")
	}
	if bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)) != nil {
		return "", "", errors.New("wrong email or Password")
	}
	access, err := s.generateAccessToken(user.ID, string(user.Role))
	if err != nil {
		return "", "", err
	}
	refresh, err := s.generateRefreshToken(user.ID)
	if err != nil {
		return "", "", err
	}
	return access, refresh, err

}

func (s *Service) generateAccessToken(userID uint, role string) (string, error) {

	claims := jwt.MapClaims{
		"user_id": userID,
		"role":    role,
		"exp":     time.Now().Add(15 * time.Minute).Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(s.JWTSecret))
}

func (s *Service) generateRefreshToken(userID uint) (string, error) {

	claims := jwt.MapClaims{
		"user_id": userID,
		"exp":     time.Now().Add(7 * 24 * time.Hour).Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(s.JWTSecret))
}
