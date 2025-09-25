package cmd

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"
)

// listCmd représente la commande list
var listCmd = &cobra.Command{
	Use:   "list",
	Short: "Lister tous les contacts",
	Long: `Affiche tous les contacts stockés dans le système dans un tableau formaté.

Exemples:
  mini-crm list`,
	RunE: func(cmd *cobra.Command, args []string) error {
		// Récupérer tous les contacts
		contacts, err := store.GetAllContacts()
		if err != nil {
			return fmt.Errorf("erreur lors de la récupération des contacts: %w", err)
		}

		// Vérifier s'il y a des contacts
		if len(contacts) == 0 {
			fmt.Println("📋 Aucun contact trouvé.")
			return nil
		}

		// Afficher l'en-tête
		fmt.Println("\n📋 Liste des contacts")
		fmt.Println(strings.Repeat("=", 60))
		fmt.Printf("%-5s %-25s %-30s\n", "ID", "Nom", "Email")
		fmt.Println(strings.Repeat("-", 60))

		// Afficher chaque contact
		for _, contact := range contacts {
			fmt.Printf("%-5d %-25s %-30s\n", contact.ID, contact.Nom, contact.Email)
		}

		fmt.Println(strings.Repeat("-", 60))
		fmt.Printf("Total: %d contact(s)\n\n", len(contacts))

		return nil
	},
}

func init() {
	rootCmd.AddCommand(listCmd)
}
