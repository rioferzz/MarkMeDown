package models

import "gorm.io/gorm"

type ActivityLog struct {
gorm.Model
UserID     uint   `gorm:"not null"`
Action     string `gorm:"not null"` // created, updated, deleted, favorited, etc.
EntityType string `gorm:"not null"` // note, category, tag
EntityID   uint   `gorm:"not null"`
Details    string `gorm:"type:text"`
User       User
}