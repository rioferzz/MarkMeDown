package repositories

import (
	"fmt"
    "testing"

    "markmedown/models"
    "github.com/glebarez/sqlite"
    "gorm.io/gorm"
)

func setupNoteTestDB(t *testing.T) *gorm.DB {
    db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
    if err != nil {
        t.Fatalf("failed to open in-memory db: %v", err)
    }
    // Migrate related models
    if err := db.AutoMigrate(&models.User{}, &models.Note{}, &models.Category{}, &models.Tag{}); err != nil {
        t.Fatalf("migration failed: %v", err)
    }
    return db
}

func createTestUser(db *gorm.DB) models.User {
    user := models.User{Email: "test@test.com", Password: "hash"}
    db.Create(&user)
    return user
}

func TestNoteRepo_CRUD(t *testing.T) {
    db := setupNoteTestDB(t)
    user := createTestUser(db)
    repo := NewNoteRepository(db)

    // Create
    note := &models.Note{Title: "Title 1", Content: "Content", UserID: user.ID, Status: "active"}
    err := repo.Create(note)
    if err != nil {
        t.Fatalf("create failed: %v", err)
    }
    if note.ID == 0 {
        t.Error("expected note ID to be set")
    }

    // Find by ID
    found, err := repo.FindByID(note.ID, user.ID)
    if err != nil {
        t.Fatalf("find failed: %v", err)
    }
    if found.Title != "Title 1" {
        t.Errorf("title mismatch: expected %s, got %s", "Title 1", found.Title)
    }

    // Update
    found.Title = "Updated"
    err = repo.Update(found)
    if err != nil {
        t.Fatalf("update failed: %v", err)
    }
    updated, _ := repo.FindByID(note.ID, user.ID)
    if updated.Title != "Updated" {
        t.Errorf("expected Updated, got %s", updated.Title)
    }

    // Soft delete
    err = repo.SoftDelete(note.ID, user.ID)
    if err != nil {
        t.Fatalf("soft delete failed: %v", err)
    }
    _, err = repo.FindByID(note.ID, user.ID)
    if err == nil {
        t.Error("expected error after soft delete")
    }
}

func TestNoteRepo_FindAllPagination(t *testing.T) {
    db := setupNoteTestDB(t)
    user := createTestUser(db)
    repo := NewNoteRepository(db)

    for i := 0; i < 5; i++ {
        repo.Create(&models.Note{Title: fmt.Sprintf("Note %d", i), Content: "c", UserID: user.ID})
    }

    notes, total, err := repo.FindAll(user.ID, 1, 2, "", "")
    if err != nil {
        t.Fatalf("find all failed: %v", err)
    }
    if total != 5 {
        t.Errorf("expected total 5, got %d", total)
    }
    if len(notes) != 2 {
        t.Errorf("expected 2 notes on page 1, got %d", len(notes))
    }
}


