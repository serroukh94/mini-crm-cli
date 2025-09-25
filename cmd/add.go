package cmd

import (
	"bufio"
	"fmt"
	"mini-crm/models"
	"os"
	"strings"

	"github.com/spf13/cobra"
)

var (
	// Flags pour la commande add
	addNom   string
	addEmail string
)

// addCmd représente la commande add
var addCmd = &cobra.Command{
	Use:   "add",
	Short: "Ajouter un nouveau contact",
	Long: `Ajoute un nouveau contact au système.

Vous pouvez soit utiliser les flags --nom et --email, soit laisser la commande 
vous demander les informations de manière interactive.

Exemples:
  mini-crm add --nom "Jean Dupont" --email "jean.dupont@email.com"
  mini-crm add  # Mode interactif`,
	RunE: func(cmd *cobra.Command, args []string) error {
		var nom, email string

		// Si les flags sont fournis, les utiliser
		if addNom != "" && addEmail != "" {
			nom = addNom
			email = addEmail
		} else {
			// Sinon, demander les informations de manière interactive
			scanner := bufio.NewScanner(os.Stdin)

			fmt.Print("Nom: ")
			if !scanner.Scan() {
				return fmt.Errorf("erreur de lecture du nom")
			}
			nom = strings.TrimSpace(scanner.Text())
			if nom == "" {
				return fmt.Errorf("le nom ne peut pas être vide")
			}

			fmt.Print("Email: ")
			if !scanner.Scan() {
				return fmt.Errorf("erreur de lecture de l'email")
			}
			email = strings.TrimSpace(scanner.Text())
			if email == "" {
				return fmt.Errorf("l'email ne peut pas être vide")
			}

			if err := scanner.Err(); err != nil {
				return fmt.Errorf("erreur de lecture: %w", err)
			}
		}

		// Créer le contact
		contact := &models.Contact{
			Nom:   nom,
			Email: email,
		}

		// Ajouter le contact via le store
		if err := store.AddContact(contact); err != nil {
			return fmt.Errorf("erreur lors de l'ajout du contact: %w", err)
		}

		fmt.Printf("✅ Contact ajouté avec succès!\n")
		fmt.Printf("ID: %d\n", contact.ID)
		fmt.Printf("Nom: %s\n", contact.Nom)
		fmt.Printf("Email: %s\n", contact.Email)

		return nil
	},
}

func init() {
	rootCmd.AddCommand(addCmd)

	// Définir les flags pour la commande add
	addCmd.Flags().StringVar(&addNom, "nom", "", "Nom du contact")
	addCmd.Flags().StringVar(&addEmail, "email", "", "Email du contact")
}
