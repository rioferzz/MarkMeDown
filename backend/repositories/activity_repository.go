package repositories

import (
"markmedown/models"
"gorm.io/gorm"
)

type ActivityRepository interface {
Log(activity *models.ActivityLog) error
GetByUser(userID uint, limit int) ([]models.ActivityLog, error)
}

type activityRepo struct {
db *gorm.DB
}

func NewActivityRepository(db *gorm.DB) ActivityRepository {
return &activityRepo{db}
}

func (r *activityRepo) Log(activity *models.ActivityLog) error {
return r.db.Create(activity).Error
}

func (r *activityRepo) GetByUser(userID uint, limit int) ([]models.ActivityLog, error) {
var logs []models.ActivityLog
err := r.db.Where("user_id = ?", userID).Order("created_at desc").Limit(limit).Find(&logs).Error
return logs, err
}