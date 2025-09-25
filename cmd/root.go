package cmd

import (
	"fmt"
	"mini-crm/config"
	"mini-crm/storage"
	"os"

	"github.com/spf13/cobra"
)

var (
	// cfgFile contient le chemin du fichier de configuration
	cfgFile string

	// store est l'instance globale du système de stockage
	store storage.Storer

	// cfg est la configuration globale de l'application
	cfg *config.Config
)

// rootCmd représente la commande de base quand appelée sans sous-commandes
var rootCmd = &cobra.Command{
	Use:   "mini-crm",
	Short: "Un gestionnaire de contacts simple et efficace en ligne de commande",
	Long: `Mini-CRM CLI est un gestionnaire de contacts simple et efficace écrit en Go.
Il permet de gérer vos contacts avec une interface en ligne de commande moderne.

Caractéristiques:
- Gestion complète des contacts (CRUD)
- Support de multiples backends de stockage (GORM/SQLite, JSON, mémoire)
- Configuration externe via fichier YAML
- Interface en ligne de commande professionnelle`,
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		// Charger la configuration
		var err error
		cfg, err = config.LoadConfig()
		if err != nil {
			return fmt.Errorf("erreur de chargement de la configuration: %w", err)
		}

		// Créer l'instance du store
		store, err = cfg.CreateStore()
		if err != nil {
			return fmt.Errorf("erreur de création du store: %w", err)
		}

		return nil
	},
	PersistentPostRun: func(cmd *cobra.Command, args []string) {
		// Fermer le store si nécessaire
		if store != nil {
			if err := store.Close(); err != nil {
				fmt.Printf("Erreur lors de la fermeture du store: %v\n", err)
			}
		}
	},
	Run: func(cmd *cobra.Command, args []string) {
		// Si aucune sous-commande n'est fournie, afficher l'aide
		cmd.Help()
	},
}

// Execute ajoute toutes les sous-commandes à la commande root et configure les flags appropriés
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	// Définir les flags globaux
	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "fichier de configuration (par défaut: config.yaml)")

	// Ajouter des informations sur la version
	rootCmd.Version = "1.0.0"
}
