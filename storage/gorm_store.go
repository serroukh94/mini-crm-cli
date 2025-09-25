package storage

import (
	"errors"
	"mini-crm/models"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	_ "modernc.org/sqlite"
)

// GORMStore implémente l'interface Storer avec GORM/SQLite
type GORMStore struct {
	db *gorm.DB
}

// NewGORMStore crée une nouvelle instance de GORMStore
func NewGORMStore(databasePath string) (*GORMStore, error) {
	// Utiliser le driver SQLite moderne sans CGO
	db, err := gorm.Open(sqlite.Open(databasePath+"?_pragma=foreign_keys(1)"), &gorm.Config{})
	if err != nil {
		return nil, err
	}

	// Auto-migration du modèle Contact
	if err := db.AutoMigrate(&models.Contact{}); err != nil {
		return nil, err
	}

	return &GORMStore{db: db}, nil
}

// AddContact ajoute un nouveau contact au stockage
func (s *GORMStore) AddContact(contact *models.Contact) error {
	if contact.Nom == "" || contact.Email == "" {
		return errors.New("nom et email sont requis")
	}

	// Vérifier l'unicité de l'email
	var existingContact models.Contact
	if err := s.db.Where("email = ?", contact.Email).First(&existingContact).Error; err == nil {
		return errors.New("un contact avec cet email existe déjà")
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}

	return s.db.Create(contact).Error
}

// GetContact récupère un contact par son ID
func (s *GORMStore) GetContact(id uint) (*models.Contact, error) {
	var contact models.Contact
	if err := s.db.First(&contact, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("contact non trouvé")
		}
		return nil, err
	}
	return &contact, nil
}

// GetAllContacts récupère tous les contacts
func (s *GORMStore) GetAllContacts() ([]models.Contact, error) {
	var contacts []models.Contact
	if err := s.db.Find(&contacts).Error; err != nil {
		return nil, err
	}
	return contacts, nil
}

// UpdateContact met à jour un contact existant
func (s *GORMStore) UpdateContact(contact *models.Contact) error {
	if contact.ID == 0 {
		return errors.New("ID du contact requis")
	}

	if contact.Nom == "" || contact.Email == "" {
		return errors.New("nom et email sont requis")
	}

	// Vérifier que le contact existe
	var existingContact models.Contact
	if err := s.db.First(&existingContact, contact.ID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("contact non trouvé")
		}
		return err
	}

	// Vérifier l'unicité de l'email (sauf pour le contact actuel)
	var emailContact models.Contact
	if err := s.db.Where("email = ? AND id != ?", contact.Email, contact.ID).First(&emailContact).Error; err == nil {
		return errors.New("un autre contact avec cet email existe déjà")
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}

	// Mettre à jour les champs
	existingContact.Nom = contact.Nom
	existingContact.Email = contact.Email

	return s.db.Save(&existingContact).Error
}

// DeleteContact supprime un contact par son ID
func (s *GORMStore) DeleteContact(id uint) error {
	if id == 0 {
		return errors.New("ID du contact requis")
	}

	result := s.db.Delete(&models.Contact{}, id)
	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return errors.New("contact non trouvé")
	}

	return nil
}

// Close ferme la connexion à la base de données
func (s *GORMStore) Close() error {
	sqlDB, err := s.db.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}
