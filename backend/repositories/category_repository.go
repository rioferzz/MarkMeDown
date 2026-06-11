package repositories

import (
"markmedown/models"
"gorm.io/gorm"
)

type CategoryRepository interface {
Create(c *models.Category) error
FindByUser(userID uint) ([]models.Category, error)
FindByID(id, userID uint) (*models.Category, error)
Update(c *models.Category) error
Delete(id, userID uint) error
}

type catRepo struct {
db *gorm.DB
}

func NewCategoryRepository(db *gorm.DB) CategoryRepository {
return &catRepo{db}
}

func (r *catRepo) Create(c *models.Category) error {
return r.db.Create(c).Error
}

func (r *catRepo) FindByUser(userID uint) ([]models.Category, error) {
var cats []models.Category
err := r.db.Where("user_id = ?", userID).Find(&cats).Error
return cats, err
}

func (r *catRepo) FindByID(id, userID uint) (*models.Category, error) {
var cat models.Category
err := r.db.Where("id = ? AND user_id = ?", id, userID).First(&cat).Error
return &cat, err
}

func (r *catRepo) Update(c *models.Category) error {
return r.db.Save(c).Error
}

func (r *catRepo) Delete(id, userID uint) error {
return r.db.Where("id = ? AND user_id = ?", id, userID).Delete(&models.Category{}).Error
}