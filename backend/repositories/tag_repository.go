package repositories

import (
"markmedown/models"
"gorm.io/gorm"
)

type TagRepository interface {
Create(t *models.Tag) error
FindByUser(userID uint) ([]models.Tag, error)
FindByID(id, userID uint) (*models.Tag, error)
Delete(id, userID uint) error
}

type tagRepo struct {
db *gorm.DB
}

func NewTagRepository(db *gorm.DB) TagRepository {
return &tagRepo{db}
}

func (r *tagRepo) Create(t *models.Tag) error {
return r.db.Create(t).Error
}

func (r *tagRepo) FindByUser(userID uint) ([]models.Tag, error) {
var tags []models.Tag
err := r.db.Where("user_id = ?", userID).Find(&tags).Error
return tags, err
}

func (r *tagRepo) FindByID(id, userID uint) (*models.Tag, error) {
var tag models.Tag
err := r.db.Where("id = ? AND user_id = ?", id, userID).First(&tag).Error
return &tag, err
}

func (r *tagRepo) Delete(id, userID uint) error {
return r.db.Where("id = ? AND user_id = ?", id, userID).Delete(&models.Tag{}).Error
}