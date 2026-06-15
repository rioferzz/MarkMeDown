package repositories

import (
    "testing"

    "markmedown/models"
    "github.com/glebarez/sqlite"
    "gorm.io/gorm"
)

func setupTestDB(t *testing.T) *gorm.DB {
    db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
    if err != nil {
        t.Fatalf("failed to open in-memory db: %v", err)
    }
    // Migrate only the required model
    if err := db.AutoMigrate(&models.User{}); err != nil {
        t.Fatalf("migration failed: %v", err)
    }
    return db
}

func TestUserRepo_CreateAndFindByEmail(t *testing.T) {
    db := setupTestDB(t)
    repo := NewUserRepository(db)

    user := &models.User{Email: "test@example.com", Password: "secret123"}
    err := repo.Create(user)
    if err != nil {
        t.Fatalf("expected no error, got %v", err)
    }
    if user.ID == 0 {
        t.Error("expected user ID to be set")
    }

    found, err := repo.FindByEmail("test@example.com")
    if err != nil {
        t.Fatalf("expected to find user, got %v", err)
    }
    if found.Email != user.Email {
        t.Errorf("email mismatch: expected %s, got %s", user.Email, found.Email)
    }
}

func TestUserRepo_DuplicateEmail(t *testing.T) {
    db := setupTestDB(t)
    repo := NewUserRepository(db)

    repo.Create(&models.User{Email: "dup@example.com", Password: "secret"})
    err := repo.Create(&models.User{Email: "dup@example.com", Password: "secret"})
    if err == nil {
        t.Error("expected duplicate error, got nil")
    }
}