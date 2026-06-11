package repositories

import (
"markmedown/models"
"gorm.io/gorm"
)

type NoteRepository interface {
Create(note *models.Note) error
FindByID(id, userID uint) (*models.Note, error)
FindAll(userID uint, page, limit int, search string, status string) ([]models.Note, int64, error)
Update(note *models.Note) error
SoftDelete(id, userID uint) error
ToggleFavorite(id, userID uint) error
}

type noteRepo struct {
db *gorm.DB
}

func NewNoteRepository(db *gorm.DB) NoteRepository {
return &noteRepo{db}
}

func (r *noteRepo) Create(note *models.Note) error {
return r.db.Create(note).Error
}

func (r *noteRepo) FindByID(id, userID uint) (*models.Note, error) {
var note models.Note
err := r.db.Preload("Category").Preload("Tags").
Where("id = ? AND user_id = ?", id, userID).First(&note).Error
return &note, err
}

func (r *noteRepo) FindAll(userID uint, page, limit int, search string, status string) ([]models.Note, int64, error) {
var notes []models.Note
var total int64

query := r.db.Model(&models.Note{}).Where("user_id = ?", userID)
if search != "" {
query = query.Where("title LIKE ?", "%"+search+"%")
}
if status != "" {
query = query.Where("status = ?", status)
}
query.Count(&total)

offset := (page - 1) * limit
err := query.Preload("Category").Preload("Tags").
Offset(offset).Limit(limit).Order("updated_at desc").Find(&notes).Error
return notes, total, err
}

func (r *noteRepo) Update(note *models.Note) error {
return r.db.Save(note).Error
}

func (r *noteRepo) SoftDelete(id, userID uint) error {
return r.db.Where("id = ? AND user_id = ?", id, userID).Delete(&models.Note{}).Error
}

func (r *noteRepo) ToggleFavorite(id, userID uint) error {
var note models.Note
if err := r.db.Where("id = ? AND user_id = ?", id, userID).First(&note).Error; err != nil {
return err
}
note.IsFavorite = !note.IsFavorite
return r.db.Save(&note).Error
}