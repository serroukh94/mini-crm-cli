package storage

import (
	"encoding/json"
	"errors"
	"io/ioutil"
	"mini-crm/models"
	"os"
)

// JSONStore implémente l'interface Storer avec un fichier JSON
type JSONStore struct {
	filePath string
	contacts []models.Contact
	nextID   uint
}

// NewJSONStore crée une nouvelle instance de JSONStore
func NewJSONStore(filePath string) (*JSONStore, error) {
	store := &JSONStore{
		filePath: filePath,
		contacts: make([]models.Contact, 0),
		nextID:   1,
	}

	// Charger les contacts existants s'ils existent
	if err := store.loadFromFile(); err != nil && !os.IsNotExist(err) {
		return nil, err
	}

	return store, nil
}

// loadFromFile charge les contacts depuis le fichier JSON
func (s *JSONStore) loadFromFile() error {
	data, err := ioutil.ReadFile(s.filePath)
	if err != nil {
		return err
	}

	var fileData struct {
		Contacts []models.Contact `json:"contacts"`
		NextID   uint             `json:"next_id"`
	}

	if err := json.Unmarshal(data, &fileData); err != nil {
		return err
	}

	s.contacts = fileData.Contacts
	s.nextID = fileData.NextID

	return nil
}

// saveToFile sauvegarde les contacts dans le fichier JSON
func (s *JSONStore) saveToFile() error {
	fileData := struct {
		Contacts []models.Contact `json:"contacts"`
		NextID   uint             `json:"next_id"`
	}{
		Contacts: s.contacts,
		NextID:   s.nextID,
	}

	data, err := json.MarshalIndent(fileData, "", "  ")
	if err != nil {
		return err
	}

	return ioutil.WriteFile(s.filePath, data, 0644)
}

// findContactIndex trouve l'index d'un contact par ID
func (s *JSONStore) findContactIndex(id uint) int {
	for i, contact := range s.contacts {
		if contact.ID == id {
			return i
		}
	}
	return -1
}

// checkEmailUniqueness vérifie l'unicité d'un email
func (s *JSONStore) checkEmailUniqueness(email string, excludeID uint) bool {
	for _, contact := range s.contacts {
		if contact.Email == email && contact.ID != excludeID {
			return false
		}
	}
	return true
}

// AddContact ajoute un nouveau contact au stockage
func (s *JSONStore) AddContact(contact *models.Contact) error {
	if contact.Nom == "" || contact.Email == "" {
		return errors.New("nom et email sont requis")
	}

	// Vérifier l'unicité de l'email
	if !s.checkEmailUniqueness(contact.Email, 0) {
		return errors.New("un contact avec cet email existe déjà")
	}

	contact.ID = s.nextID
	s.nextID++
	s.contacts = append(s.contacts, *contact)

	return s.saveToFile()
}

// GetContact récupère un contact par son ID
func (s *JSONStore) GetContact(id uint) (*models.Contact, error) {
	index := s.findContactIndex(id)
	if index == -1 {
		return nil, errors.New("contact non trouvé")
	}
	return &s.contacts[index], nil
}

// GetAllContacts récupère tous les contacts
func (s *JSONStore) GetAllContacts() ([]models.Contact, error) {
	return s.contacts, nil
}

// UpdateContact met à jour un contact existant
func (s *JSONStore) UpdateContact(contact *models.Contact) error {
	if contact.ID == 0 {
		return errors.New("ID du contact requis")
	}

	if contact.Nom == "" || contact.Email == "" {
		return errors.New("nom et email sont requis")
	}

	index := s.findContactIndex(contact.ID)
	if index == -1 {
		return errors.New("contact non trouvé")
	}

	// Vérifier l'unicité de l'email
	if !s.checkEmailUniqueness(contact.Email, contact.ID) {
		return errors.New("un autre contact avec cet email existe déjà")
	}

	s.contacts[index].Nom = contact.Nom
	s.contacts[index].Email = contact.Email

	return s.saveToFile()
}

// DeleteContact supprime un contact par son ID
func (s *JSONStore) DeleteContact(id uint) error {
	if id == 0 {
		return errors.New("ID du contact requis")
	}

	index := s.findContactIndex(id)
	if index == -1 {
		return errors.New("contact non trouvé")
	}

	// Supprimer le contact du slice
	s.contacts = append(s.contacts[:index], s.contacts[index+1:]...)

	return s.saveToFile()
}

// Close ferme le stockage (rien à faire pour JSON)
func (s *JSONStore) Close() error {
	return nil
}
