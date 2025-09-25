package storage

import (
	"errors"
	"mini-crm/models"
)

// MemoryStore implémente l'interface Storer avec un stockage en mémoire
type MemoryStore struct {
	contacts map[uint]models.Contact
	nextID   uint
}

// NewMemoryStore crée une nouvelle instance de MemoryStore
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		contacts: make(map[uint]models.Contact),
		nextID:   1,
	}
}

// checkEmailUniqueness vérifie l'unicité d'un email
func (s *MemoryStore) checkEmailUniqueness(email string, excludeID uint) bool {
	for _, contact := range s.contacts {
		if contact.Email == email && contact.ID != excludeID {
			return false
		}
	}
	return true
}

// AddContact ajoute un nouveau contact au stockage
func (s *MemoryStore) AddContact(contact *models.Contact) error {
	if contact.Nom == "" || contact.Email == "" {
		return errors.New("nom et email sont requis")
	}

	// Vérifier l'unicité de l'email
	if !s.checkEmailUniqueness(contact.Email, 0) {
		return errors.New("un contact avec cet email existe déjà")
	}

	contact.ID = s.nextID
	s.nextID++
	s.contacts[contact.ID] = *contact

	return nil
}

// GetContact récupère un contact par son ID
func (s *MemoryStore) GetContact(id uint) (*models.Contact, error) {
	contact, exists := s.contacts[id]
	if !exists {
		return nil, errors.New("contact non trouvé")
	}
	return &contact, nil
}

// GetAllContacts récupère tous les contacts
func (s *MemoryStore) GetAllContacts() ([]models.Contact, error) {
	contacts := make([]models.Contact, 0, len(s.contacts))
	for _, contact := range s.contacts {
		contacts = append(contacts, contact)
	}
	return contacts, nil
}

// UpdateContact met à jour un contact existant
func (s *MemoryStore) UpdateContact(contact *models.Contact) error {
	if contact.ID == 0 {
		return errors.New("ID du contact requis")
	}

	if contact.Nom == "" || contact.Email == "" {
		return errors.New("nom et email sont requis")
	}

	// Vérifier que le contact existe
	if _, exists := s.contacts[contact.ID]; !exists {
		return errors.New("contact non trouvé")
	}

	// Vérifier l'unicité de l'email
	if !s.checkEmailUniqueness(contact.Email, contact.ID) {
		return errors.New("un autre contact avec cet email existe déjà")
	}

	s.contacts[contact.ID] = *contact
	return nil
}

// DeleteContact supprime un contact par son ID
func (s *MemoryStore) DeleteContact(id uint) error {
	if id == 0 {
		return errors.New("ID du contact requis")
	}

	if _, exists := s.contacts[id]; !exists {
		return errors.New("contact non trouvé")
	}

	delete(s.contacts, id)
	return nil
}

// Close ferme le stockage (rien à faire pour la mémoire)
func (s *MemoryStore) Close() error {
	return nil
}
