package models

import "gorm.io/gorm"

type Tag struct {
gorm.Model
Name   string `gorm:"not null"`
UserID uint   `gorm:"not null"`
User   User
Notes  []Note `gorm:"many2many:note_tags;"`
}