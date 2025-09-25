package storage

import "mini-crm/models"

// Storer définit l'interface pour tous les systèmes de stockage
type Storer interface {
	// AddContact ajoute un nouveau contact au stockage
	AddContact(contact *models.Contact) error

	// GetContact récupère un contact par son ID
	GetContact(id uint) (*models.Contact, error)

	// GetAllContacts récupère tous les contacts
	GetAllContacts() ([]models.Contact, error)

	// UpdateContact met à jour un contact existant
	UpdateContact(contact *models.Contact) error

	// DeleteContact supprime un contact par son ID
	DeleteContact(id uint) error

	// Close ferme la connexion au système de stockage
	Close() error
}
