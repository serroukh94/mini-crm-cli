package models

import (
	"gorm.io/gorm"
)

// Contact représente un contact dans notre CRM
type Contact struct {
	ID    uint   `gorm:"primarykey" json:"id"`
	Nom   string `gorm:"not null" json:"nom"`
	Email string `gorm:"not null;unique" json:"email"`
	gorm.Model
}

// TableName spécifie le nom de la table pour GORM
func (Contact) TableName() string {
	return "contacts"
}
