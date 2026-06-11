package models

import "gorm.io/gorm"

type User struct {
gorm.Model
Email    string `gorm:"uniqueIndex;not null"`
Password string `gorm:"not null"`
Notes    []Note
Categories []Category
Tags       []Tag
}