package services

import (
"errors"
"markmedown/config"
"markmedown/models"
"markmedown/repositories"
"time"

"github.com/golang-jwt/jwt/v5"
"golang.org/x/crypto/bcrypt"
)

type AuthService interface {
Register(email, password string) (*models.User, error)
Login(email, password string) (string, error)
ValidateToken(tokenString string) (uint, error)
}

type authSvc struct {
userRepo repositories.UserRepository
cfg      *config.Config
}

func NewAuthService(userRepo repositories.UserRepository, cfg *config.Config) AuthService {
return &authSvc{userRepo, cfg}
}

func (s *authSvc) Register(email, password string) (*models.User, error) {
if len(password) < 8 {
return nil, errors.New("password must be at least 8 characters")
}

// Check uniqueness
_, err := s.userRepo.FindByEmail(email)
if err == nil {
return nil, errors.New("email already registered")
}

hashed, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
if err != nil {
return nil, err
}

user := &models.User{
Email:    email,
Password: string(hashed),
}
if err := s.userRepo.Create(user); err != nil {
return nil, err
}
return user, nil
}

func (s *authSvc) Login(email, password string) (string, error) {
user, err := s.userRepo.FindByEmail(email)
if err != nil {
return "", errors.New("invalid email or password")
}
if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
return "", errors.New("invalid email or password")
}

token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
"user_id": user.ID,
"exp":     time.Now().Add(72 * time.Hour).Unix(),
})
tokenString, err := token.SignedString([]byte(s.cfg.JWTSecret))
if err != nil {
return "", err
}
return tokenString, nil
}

func (s *authSvc) ValidateToken(tokenString string) (uint, error) {
token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
return []byte(s.cfg.JWTSecret), nil
})
if err != nil || !token.Valid {
return 0, errors.New("invalid token")
}
claims, ok := token.Claims.(jwt.MapClaims)
if !ok {
return 0, errors.New("invalid claims")
}
userID := uint(claims["user_id"].(float64))
return userID, nil
}