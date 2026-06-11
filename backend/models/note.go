package models

import (
"gorm.io/gorm"
)

type Note struct {
gorm.Model
Title      string    `gorm:"not null"`
Content    string    `gorm:"type:text;not null"`
Status     string    `gorm:"default:'active'"` // active / archived
IsFavorite bool      `gorm:"default:false"`
DeletedAt  gorm.DeletedAt `gorm:"index"`
UserID     uint      `gorm:"not null"`
User       User
CategoryID *uint
Category   *Category
Tags       []Tag     `gorm:"many2many:note_tags;"`
}