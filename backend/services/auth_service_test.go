package services

import (
	"testing"

	"markmedown/config"
	"markmedown/models"

	"gorm.io/gorm"
	"golang.org/x/crypto/bcrypt"
)

type mockUserRepo struct {
	users map[string]*models.User
	err   error
}

func (m *mockUserRepo) Create(user *models.User) error {
	if m.err != nil {
		return m.err
	}
	if _, exists := m.users[user.Email]; exists {
		return gorm.ErrDuplicatedKey
	}
	user.ID = uint(len(m.users) + 1)
	m.users[user.Email] = user
	return nil
}

func (m *mockUserRepo) FindByEmail(email string) (*models.User, error) {
	if m.err != nil {
		return nil, m.err
	}
	user, ok := m.users[email]
	if !ok {
		return nil, gorm.ErrRecordNotFound
	}
	return user, nil
}

func (m *mockUserRepo) FindByID(id uint) (*models.User, error) {
	for _, u := range m.users {
		if u.ID == id {
			return u, nil
		}
	}
	return nil, gorm.ErrRecordNotFound
}

func setupAuthService() AuthService {
	cfg := &config.Config{JWTSecret: "test-secret"}
	return NewAuthService(&mockUserRepo{users: make(map[string]*models.User)}, cfg)
}

func TestAuthService_Register_Success(t *testing.T) {
	svc := setupAuthService()
	user, err := svc.Register("new@user.com", "password123")
	if err != nil {
		t.Fatalf("expected success, got %v", err)
	}
	if user.Email != "new@user.com" {
		t.Errorf("email mismatch")
	}
	// Verify password is hashed
	if user.Password == "password123" {
		t.Error("password should be hashed")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte("password123")); err != nil {
		t.Error("password hash mismatch")
	}
}

func TestAuthService_Register_ShortPassword(t *testing.T) {
	svc := setupAuthService()
	_, err := svc.Register("a@b.com", "short")
	if err == nil {
		t.Error("expected error for short password")
	}
}

func TestAuthService_Register_Duplicate(t *testing.T) {
	svc := setupAuthService()
	svc.Register("dup@test.com", "password123")
	_, err := svc.Register("dup@test.com", "password123")
	if err == nil {
		t.Error("expected duplicate error")
	}
}

func TestAuthService_Login_Success(t *testing.T) {
	svc := setupAuthService()
	svc.Register("login@test.com", "password123")
	token, err := svc.Login("login@test.com", "password123")
	if err != nil {
		t.Fatalf("expected successful login, got %v", err)
	}
	if token == "" {
		t.Error("token should not be empty")
	}
}

func TestAuthService_Login_WrongPassword(t *testing.T) {
	svc := setupAuthService()
	svc.Register("login2@test.com", "password123")
	_, err := svc.Login("login2@test.com", "wrong")
	if err == nil {
		t.Error("expected error for wrong password")
	}
}

func TestAuthService_ValidateToken(t *testing.T) {
	svc := setupAuthService()
	user, _ := svc.Register("token@test.com", "password123")
	token, _ := svc.Login("token@test.com", "password123")
	userID, err := svc.ValidateToken(token)
	if err != nil {
		t.Fatalf("expected valid token, got %v", err)
	}
	if userID != user.ID {
		t.Errorf("user ID mismatch: expected %d, got %d", user.ID, userID)
	}
}