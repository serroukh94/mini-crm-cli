package config

import (
	"fmt"
	"mini-crm/storage"

	"github.com/spf13/viper"
)

// Config représente la configuration de l'application
type Config struct {
	Storage StorageConfig `mapstructure:"storage"`
	App     AppConfig     `mapstructure:"app"`
}

// StorageConfig représente la configuration du stockage
type StorageConfig struct {
	Type string     `mapstructure:"type"`
	GORM GORMConfig `mapstructure:"gorm"`
	JSON JSONConfig `mapstructure:"json"`
}

// GORMConfig représente la configuration GORM
type GORMConfig struct {
	DatabasePath string `mapstructure:"database_path"`
}

// JSONConfig représente la configuration JSON
type JSONConfig struct {
	FilePath string `mapstructure:"file_path"`
}

// AppConfig représente la configuration générale de l'application
type AppConfig struct {
	Name    string `mapstructure:"name"`
	Version string `mapstructure:"version"`
}

// LoadConfig charge la configuration depuis le fichier config.yaml
func LoadConfig() (*Config, error) {
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath(".")

	// Valeurs par défaut
	viper.SetDefault("storage.type", "memory")
	viper.SetDefault("storage.gorm.database_path", "mini-crm.db")
	viper.SetDefault("storage.json.file_path", "contacts.json")
	viper.SetDefault("app.name", "Mini-CRM CLI")
	viper.SetDefault("app.version", "1.0.0")

	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); ok {
			// Le fichier de configuration n'existe pas, utiliser les valeurs par défaut
			fmt.Println("Fichier config.yaml non trouvé, utilisation des valeurs par défaut")
		} else {
			return nil, fmt.Errorf("erreur lors de la lecture du fichier de configuration: %w", err)
		}
	}

	var config Config
	if err := viper.Unmarshal(&config); err != nil {
		return nil, fmt.Errorf("erreur lors du parsing de la configuration: %w", err)
	}

	return &config, nil
}

// CreateStore crée une instance de store selon la configuration
func (c *Config) CreateStore() (storage.Storer, error) {
	switch c.Storage.Type {
	case "gorm":
		return storage.NewGORMStore(c.Storage.GORM.DatabasePath)
	case "json":
		return storage.NewJSONStore(c.Storage.JSON.FilePath)
	case "memory":
		return storage.NewMemoryStore(), nil
	default:
		return nil, fmt.Errorf("type de stockage non supporté: %s", c.Storage.Type)
	}
}
