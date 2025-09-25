package cmd

import (
	"bufio"
	"fmt"
	"mini-crm/models"
	"os"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
)

var (
	// Flags pour la commande update
	updateID    uint
	updateNom   string
	updateEmail string
)

// updateCmd représente la commande update
var updateCmd = &cobra.Command{
	Use:   "update",
	Short: "Mettre à jour un contact existant",
	Long: `Met à jour les informations d'un contact existant.

Vous pouvez soit utiliser les flags --id, --nom et --email, soit laisser la commande 
vous guider de manière interactive.

Exemples:
  mini-crm update --id 1 --nom "Jean Dupont" --email "nouveau.email@example.com"
  mini-crm update  # Mode interactif`,
	RunE: func(cmd *cobra.Command, args []string) error {
		var id uint
		var nom, email string

		// Si l'ID est fourni via flag
		if updateID != 0 {
			id = updateID
		} else {
			// Mode interactif pour obtenir l'ID
			scanner := bufio.NewScanner(os.Stdin)

			// Afficher d'abord la liste des contacts
			fmt.Println("📋 Contacts existants:")
			contacts, err := store.GetAllContacts()
			if err != nil {
				return fmt.Errorf("erreur lors de la récupération des contacts: %w", err)
			}

			if len(contacts) == 0 {
				fmt.Println("Aucun contact à mettre à jour.")
				return nil
			}

			fmt.Printf("%-5s %-25s %-30s\n", "ID", "Nom", "Email")
			fmt.Println(strings.Repeat("-", 60))
			for _, contact := range contacts {
				fmt.Printf("%-5d %-25s %-30s\n", contact.ID, contact.Nom, contact.Email)
			}
			fmt.Println()

			fmt.Print("Entrez l'ID du contact à mettre à jour: ")
			if !scanner.Scan() {
				return fmt.Errorf("erreur de lecture de l'ID")
			}

			idStr := strings.TrimSpace(scanner.Text())
			parsedID, err := strconv.ParseUint(idStr, 10, 32)
			if err != nil {
				return fmt.Errorf("ID invalide: %w", err)
			}
			id = uint(parsedID)
		}

		// Récupérer le contact existant
		existingContact, err := store.GetContact(id)
		if err != nil {
			return fmt.Errorf("erreur lors de la récupération du contact: %w", err)
		}

		// Si les flags nom et email sont fournis, les utiliser
		if updateNom != "" && updateEmail != "" {
			nom = updateNom
			email = updateEmail
		} else {
			// Mode interactif pour obtenir les nouvelles informations
			scanner := bufio.NewScanner(os.Stdin)

			fmt.Printf("\n📝 Contact actuel:\n")
			fmt.Printf("ID: %d\n", existingContact.ID)
			fmt.Printf("Nom: %s\n", existingContact.Nom)
			fmt.Printf("Email: %s\n\n", existingContact.Email)

			fmt.Printf("Nouveau nom (ou Entrée pour garder '%s'): ", existingContact.Nom)
			if !scanner.Scan() {
				return fmt.Errorf("erreur de lecture du nom")
			}
			nom = strings.TrimSpace(scanner.Text())
			if nom == "" {
				nom = existingContact.Nom
			}

			fmt.Printf("Nouvel email (ou Entrée pour garder '%s'): ", existingContact.Email)
			if !scanner.Scan() {
				return fmt.Errorf("erreur de lecture de l'email")
			}
			email = strings.TrimSpace(scanner.Text())
			if email == "" {
				email = existingContact.Email
			}

			if err := scanner.Err(); err != nil {
				return fmt.Errorf("erreur de lecture: %w", err)
			}
		}

		// Créer le contact mis à jour
		updatedContact := &models.Contact{
			ID:    id,
			Nom:   nom,
			Email: email,
		}

		// Mettre à jour via le store
		if err := store.UpdateContact(updatedContact); err != nil {
			return fmt.Errorf("erreur lors de la mise à jour du contact: %w", err)
		}

		fmt.Printf("✅ Contact mis à jour avec succès!\n")
		fmt.Printf("ID: %d\n", updatedContact.ID)
		fmt.Printf("Nom: %s\n", updatedContact.Nom)
		fmt.Printf("Email: %s\n", updatedContact.Email)

		return nil
	},
}

func init() {
	rootCmd.AddCommand(updateCmd)

	// Définir les flags pour la commande update
	updateCmd.Flags().UintVar(&updateID, "id", 0, "ID du contact à mettre à jour")
	updateCmd.Flags().StringVar(&updateNom, "nom", "", "Nouveau nom du contact")
	updateCmd.Flags().StringVar(&updateEmail, "email", "", "Nouvel email du contact")
}
