package cmd

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
)

var (
	// Flags pour la commande delete
	deleteID    uint
	deleteForce bool
)

// deleteCmd représente la commande delete
var deleteCmd = &cobra.Command{
	Use:   "delete",
	Short: "Supprimer un contact",
	Long: `Supprime un contact existant du système.

Par défaut, une confirmation est demandée avant la suppression, sauf si le flag --force est utilisé.

Exemples:
  mini-crm delete --id 1
  mini-crm delete --id 1 --force  # Suppression sans confirmation
  mini-crm delete  # Mode interactif`,
	RunE: func(cmd *cobra.Command, args []string) error {
		var id uint

		// Si l'ID est fourni via flag
		if deleteID != 0 {
			id = deleteID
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
				fmt.Println("Aucun contact à supprimer.")
				return nil
			}

			fmt.Printf("%-5s %-25s %-30s\n", "ID", "Nom", "Email")
			fmt.Println(strings.Repeat("-", 60))
			for _, contact := range contacts {
				fmt.Printf("%-5d %-25s %-30s\n", contact.ID, contact.Nom, contact.Email)
			}
			fmt.Println()

			fmt.Print("Entrez l'ID du contact à supprimer: ")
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

		// Récupérer le contact avant suppression pour affichage
		contact, err := store.GetContact(id)
		if err != nil {
			return fmt.Errorf("erreur lors de la récupération du contact: %w", err)
		}

		// Demander confirmation si --force n'est pas utilisé
		if !deleteForce {
			scanner := bufio.NewScanner(os.Stdin)
			fmt.Printf("⚠️  Êtes-vous sûr de vouloir supprimer le contact '%s' (%s) ? (o/n): ", contact.Nom, contact.Email)

			if !scanner.Scan() {
				return fmt.Errorf("erreur de lecture de la confirmation")
			}

			confirmation := strings.ToLower(strings.TrimSpace(scanner.Text()))
			if confirmation != "o" && confirmation != "oui" && confirmation != "y" && confirmation != "yes" {
				fmt.Println("❌ Suppression annulée.")
				return nil
			}

			if err := scanner.Err(); err != nil {
				return fmt.Errorf("erreur de lecture: %w", err)
			}
		}

		// Supprimer le contact
		if err := store.DeleteContact(id); err != nil {
			return fmt.Errorf("erreur lors de la suppression du contact: %w", err)
		}

		fmt.Printf("✅ Contact '%s' supprimé avec succès!\n", contact.Nom)

		return nil
	},
}

func init() {
	rootCmd.AddCommand(deleteCmd)

	// Définir les flags pour la commande delete
	deleteCmd.Flags().UintVar(&deleteID, "id", 0, "ID du contact à supprimer")
	deleteCmd.Flags().BoolVar(&deleteForce, "force", false, "Supprimer sans demander de confirmation")
}
