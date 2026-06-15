package services

import (
	"fmt"
	"testing"

	"markmedown/models"
)

// Mock repositories for NoteService
type mockNoteRepo struct {
	notes  map[uint]*models.Note
	nextID uint
}

func (m *mockNoteRepo) Create(note *models.Note) error {
	note.ID = m.nextID
	m.nextID++
	m.notes[note.ID] = note
	return nil
}

func (m *mockNoteRepo) FindByID(id, userID uint) (*models.Note, error) {
	note, ok := m.notes[id]
	if !ok || note.UserID != userID {
		return nil, fmt.Errorf("not found")
	}
	return note, nil
}

func (m *mockNoteRepo) FindAll(userID uint, page, limit int, search string, status string) ([]models.Note, int64, error) {
	var notes []models.Note
	for _, n := range m.notes {
		if n.UserID == userID {
			notes = append(notes, *n)
		}
	}
	total := int64(len(notes))
	return notes, total, nil
}

func (m *mockNoteRepo) Update(note *models.Note) error {
	m.notes[note.ID] = note
	return nil
}

func (m *mockNoteRepo) SoftDelete(id, userID uint) error {
	delete(m.notes, id)
	return nil
}

func (m *mockNoteRepo) ToggleFavorite(id, userID uint) error {
	note, ok := m.notes[id]
	if !ok || note.UserID != userID {
		return fmt.Errorf("not found")
	}
	note.IsFavorite = !note.IsFavorite
	return nil
}

type mockTagRepo struct{}

func (m *mockTagRepo) Create(t *models.Tag) error              { return nil }
func (m *mockTagRepo) FindByUser(userID uint) ([]models.Tag, error) { return nil, nil }
func (m *mockTagRepo) FindByID(id, userID uint) (*models.Tag, error) { return nil, nil }
func (m *mockTagRepo) Delete(id, userID uint) error             { return nil }

type mockActivityRepo struct{}

func (m *mockActivityRepo) Log(activity *models.ActivityLog) error            { return nil }
func (m *mockActivityRepo) GetByUser(userID uint, limit int) ([]models.ActivityLog, error) { return nil, nil }

func setupNoteService() NoteService {
	return NewNoteService(
		&mockNoteRepo{notes: make(map[uint]*models.Note), nextID: 1},
		&mockTagRepo{},
		&mockActivityRepo{},
	)
}

func TestNoteService_CreateNote(t *testing.T) {
	svc := setupNoteService()
	note, err := svc.Create(1, "My Note", "# Hello", "active", nil, nil)
	if err != nil {
		t.Fatalf("expected success, got %v", err)
	}
	if note.ID == 0 {
		t.Error("expected ID to be set")
	}
	if note.Title != "My Note" {
		t.Error("title mismatch")
	}
}

func TestNoteService_ToggleFavorite(t *testing.T) {
	svc := setupNoteService()
	note, _ := svc.Create(1, "Fav", "content", "active", nil, nil)
	err := svc.ToggleFavorite(note.ID, 1)
	if err != nil {
		t.Fatalf("toggle failed: %v", err)
	}
	updated, _ := svc.GetByID(note.ID, 1)
	if !updated.IsFavorite {
		t.Error("expected favorite to be true")
	}
}

func TestNoteService_SoftDelete(t *testing.T) {
	svc := setupNoteService()
	note, _ := svc.Create(1, "Delete", "content", "active", nil, nil)
	err := svc.SoftDelete(note.ID, 1)
	if err != nil {
		t.Fatalf("soft delete failed: %v", err)
	}
	_, err = svc.GetByID(note.ID, 1)
	if err == nil {
		t.Error("expected error after deletion")
	}
}