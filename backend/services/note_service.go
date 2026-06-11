package services

import (
"markmedown/models"
"markmedown/repositories"
)

type NoteService interface {
Create(userID uint, title, content string, status string, categoryID *uint, tagIDs []uint) (*models.Note, error)
GetByID(id, userID uint) (*models.Note, error)
GetAll(userID uint, page, limit int, search, status string) ([]models.Note, int64, error)
Update(note *models.Note, tagIDs []uint) error
SoftDelete(id, userID uint) error
ToggleFavorite(id, userID uint) error
}

type noteSvc struct {
noteRepo     repositories.NoteRepository
tagRepo      repositories.TagRepository
activityRepo repositories.ActivityRepository
}

func NewNoteService(noteRepo repositories.NoteRepository, tagRepo repositories.TagRepository, activityRepo repositories.ActivityRepository) NoteService {
return &noteSvc{noteRepo, tagRepo, activityRepo}
}

func (s *noteSvc) Create(userID uint, title, content, status string, categoryID *uint, tagIDs []uint) (*models.Note, error) {
note := models.Note{
Title:      title,
Content:    content,
Status:     status,
UserID:     userID,
CategoryID: categoryID,
}
// Attach tags
if len(tagIDs) > 0 {
for _, tid := range tagIDs {
tag, err := s.tagRepo.FindByID(tid, userID)
if err == nil {
note.Tags = append(note.Tags, *tag)
}
}
}
if err := s.noteRepo.Create(&note); err != nil {
return nil, err
}
// Activity log
s.activityRepo.Log(&models.ActivityLog{
UserID:     userID,
Action:     "created",
EntityType: "note",
EntityID:   note.ID,
Details:    title,
})
return &note, nil
}

func (s *noteSvc) GetByID(id, userID uint) (*models.Note, error) {
return s.noteRepo.FindByID(id, userID)
}

func (s *noteSvc) GetAll(userID uint, page, limit int, search, status string) ([]models.Note, int64, error) {
return s.noteRepo.FindAll(userID, page, limit, search, status)
}

func (s *noteSvc) Update(note *models.Note, tagIDs []uint) error {
// Replace tags
note.Tags = nil
if len(tagIDs) > 0 {
for _, tid := range tagIDs {
tag, err := s.tagRepo.FindByID(tid, note.UserID)
if err == nil {
note.Tags = append(note.Tags, *tag)
}
}
}
if err := s.noteRepo.Update(note); err != nil {
return err
}
s.activityRepo.Log(&models.ActivityLog{
UserID:     note.UserID,
Action:     "updated",
EntityType: "note",
EntityID:   note.ID,
Details:    note.Title,
})
return nil
}

func (s *noteSvc) SoftDelete(id, userID uint) error {
if err := s.noteRepo.SoftDelete(id, userID); err != nil {
return err
}
s.activityRepo.Log(&models.ActivityLog{
UserID:     userID,
Action:     "deleted",
EntityType: "note",
EntityID:   id,
})
return nil
}

func (s *noteSvc) ToggleFavorite(id, userID uint) error {
if err := s.noteRepo.ToggleFavorite(id, userID); err != nil {
return err
}
s.activityRepo.Log(&models.ActivityLog{
UserID:     userID,
Action:     "favorited",
EntityType: "note",
EntityID:   id,
})
return nil
}