# 📱 Mini-CRM CLI

Un gestionnaire de contacts simple et efficace en ligne de commande, écrit en Go. Ce projet illustre les bonnes pratiques de développement Go, incluant une architecture en packages découplés, l'injection de dépendances via les interfaces, et une CLI professionnelle avec Cobra.

## 🚀 Fonctionnalités

- 📝 **Gestion complète des contacts (CRUD)** : Ajouter, Lister, Mettre à jour et Supprimer des contacts
- �️ **Support de multiples backends de stockage** :
  - **GORM/SQLite** : Une base de données SQL robuste contenue dans un simple fichier
  - **JSON** : Une sauvegarde simple et lisible
  - **Mémoire** : Un stockage éphémère pour les tests
- ⚙️ **Configuration externe** : Le comportement de l'application peut être modifié sans recompiler
- 🔧 **Interface en ligne de commande moderne** : Commandes et sous-commandes claires et standardisées
- 🎯 **Architecture modulaire** : Code organisé en packages découplés avec interfaces

## 🛠️ Installation et Configuration

### Prérequis
- Go 1.25.1 ou plus récent

### Installation
```bash
# Cloner le projet
git clone <votre-repo>
cd mini-crm-cli

# Installer les dépendances
go mod tidy

# Compiler l'application
go build -o mini-crm.exe
```

### Configuration

L'application utilise un fichier `config.yaml` pour sa configuration :

```yaml
# Configuration du Mini-CRM CLI
storage:
  type: "json"  # "gorm", "json", ou "memory"
  
  gorm:
    database_path: "mini-crm.db"
  
  json:
    file_path: "contacts.json"

app:
  name: "Mini-CRM CLI"
  version: "1.0.0"
```

## 📋 Utilisation

### Commandes disponibles

```bash
# Afficher l'aide
mini-crm --help

# Ajouter un contact
mini-crm add --nom "Jean Dupont" --email "jean.dupont@email.com"

# Ajouter un contact en mode interactif
mini-crm add

# Lister tous les contacts
mini-crm list

# Mettre à jour un contact
mini-crm update --id 1 --nom "Jean-Pierre Dupont" --email "jp.dupont@email.com"

# Mettre à jour en mode interactif
mini-crm update

# Supprimer un contact
mini-crm delete --id 1

# Supprimer sans confirmation
mini-crm delete --id 1 --force

# Supprimer en mode interactif
mini-crm delete
```

### Exemples d'utilisation

#### Test complet avec différents backends de stockage

**1. Stockage JSON (par défaut dans config.yaml)**
```bash
# Ajouter des contacts
mini-crm add --nom "Jean Dupont" --email "jean.dupont@email.com"
mini-crm add --nom "Marie Martin" --email "marie.martin@email.com"
mini-crm add --nom "Pierre Dubois" --email "pierre.dubois@email.com"

# Lister les contacts
mini-crm list

# Mettre à jour un contact
mini-crm update --id 1 --nom "Jean-Pierre Dupont" --email "jp.dupont@email.com"

# Supprimer un contact
mini-crm delete --id 2 --force

# Vérifier le fichier JSON généré
type contacts.json
```

**2. Stockage en mémoire**
```bash
# Modifier config.yaml pour utiliser "memory"
# Puis tester (les données ne persistent pas entre les exécutions)
mini-crm add --nom "Test User" --email "test@example.com"
mini-crm list
```

**3. Stockage GORM/SQLite**
```bash
# Modifier config.yaml pour utiliser "gorm"
# Note : Nécessite CGO activé pour la compilation
$env:CGO_ENABLED=1
go build -o mini-crm.exe
mini-crm add --nom "Database User" --email "db.user@example.com"
mini-crm list
```

## 🏗️ Architecture

Le projet suit une architecture modulaire avec séparation des responsabilités :

```
mini-crm-cli/
├── main.go                 # Point d'entrée principal
├── config.yaml            # Configuration de l'application
├── cmd/                    # Commandes Cobra
│   ├── root.go            # Commande racine
│   ├── add.go             # Commande d'ajout
│   ├── list.go            # Commande de listage
│   ├── update.go          # Commande de mise à jour
│   └── delete.go          # Commande de suppression
├── models/                 # Modèles de données
│   └── contact.go         # Structure Contact
├── storage/                # Couche de persistance
│   ├── interface.go       # Interface Storer
│   ├── gorm_store.go      # Implémentation GORM/SQLite
│   ├── json_store.go      # Implémentation JSON
│   └── memory_store.go    # Implémentation mémoire
└── config/                # Gestion de la configuration
    └── config.go          # Chargement configuration Viper
```

### Patterns utilisés

- **Interface Storer** : Abstraction permettant de changer de backend de stockage sans modifier la logique métier
- **Injection de dépendances** : Les commandes reçoivent leur store via l'interface
- **Configuration externe** : Utilisation de Viper pour la gestion de configuration
- **CLI moderne** : Structure Cobra avec sous-commandes et flags

## 🧪 Tests

```bash
# Test rapide de toutes les fonctionnalités
mini-crm add --nom "Test 1" --email "test1@example.com"
mini-crm add --nom "Test 2" --email "test2@example.com"
mini-crm list
mini-crm update --id 1 --nom "Test 1 Updated" --email "test1.updated@example.com"
mini-crm delete --id 2 --force
mini-crm list
```

## 🔧 Développement

### Ajouter un nouveau backend de stockage

1. Créer un nouveau fichier dans `storage/`
2. Implémenter l'interface `Storer`
3. Ajouter la logique de création dans la fonction de configuration
4. Mettre à jour `config.yaml` avec les nouveaux paramètres

### Ajouter une nouvelle commande

1. Créer un nouveau fichier dans `cmd/`
2. Définir la commande Cobra
3. L'ajouter à `rootCmd` dans `init()`

## 📝 Changelog

### Version 1.0.0
- ✅ CLI professionnelle avec Cobra
- ✅ Configuration externe avec Viper
- ✅ Support GORM/SQLite, JSON et mémoire
- ✅ Architecture modulaire avec interfaces
- ✅ Commandes CRUD complètes
- ✅ Mode interactif et par flags

## 🤝 Contribution

Ce projet est un cas d'étude éducatif. Les contributions pour améliorer la structure, ajouter des tests ou de nouvelles fonctionnalités sont les bienvenues !

## 📄 Licence

Projet éducatif - Libre d'utilisation et de modification.
```bash
"1`nJean Dupont`njean.dupont@email.com`n1`nMarie Martin`nmarie.martin@email.com`n2`n4`n1`nJean DUPONT`nj.dupont@entreprise.com`n3`n2`no`n2`n5" | .\mini-crm.exe
```

### Test 3 : Gestion des erreurs
```bash
"1`nTest User`ntest@email.com`n3`nabc`n3`n999`n4`nabc`n2`n5" | .\mini-crm.exe
```

### Test 4 : Voir l'aide
```bash
.\mini-crm.exe -help
```

## 🎯 Ce que tu apprends avec Go

### 📦 **Les Structures (struct)**
```go
type Contact struct {
    ID    int     // Un numéro unique
    Nom   string  // Le nom du contact
    Email string  // Son email
}
```
*Comme créer un "moule" pour tes données !*

### 🗺️ **Les Maps (dictionnaires)**
```go
var contacts = make(map[int]Contact)
```
*Une boîte magique où tu ranges tes contacts avec un numéro (clé) pour les retrouver instantanément !*

### ✅ **Le "Comma OK Idiom" (vérifier si ça existe)**
```go
contact, exists := contacts[id]
if !exists {
    fmt.Println("Oops, ce contact n'existe pas !")
}
```
*Go te dit "voici la valeur ET est-ce qu'elle existe vraiment ?"*

### 🔄 **Boucles infinies avec for**
```go
for {
    // Affiche le menu encore et encore
    if choix == "5" {
        break // Stop, on sort !
    }
}
```

### 🎛️ **Switch pour les choix**
```go
switch choix {
case "1":
    // Ajouter un contact
case "2":  
    // Lister les contacts
default:
    // Choix invalide
}
```

### 🚨 **Gestion d'erreurs (très important en Go !)**
```go
id, err := strconv.Atoi("123") // Convertir texte en nombre
if err != nil {
    fmt.Println("Erreur :", err)
    return
}
```
*Go te force à gérer les erreurs - c'est pour ton bien !*

## 🌟 Points clés à retenir

1. **Go est explicite** : Tu dois gérer chaque erreur possible
2. **Les maps sont puissantes** : Accès ultra-rapide aux données
3. **Les structures organisent** : Tout est bien rangé et typé
4. **La lecture utilisateur** : `bufio.Scanner` pour lire proprement
5. **Les packages** : `fmt`, `strconv`, `flag` sont tes amis !

## 📁 Organisation du projet

```
mini-crm/
├── main.go        # 🎯 Tout ton code ici
├── go.mod         # 📦 Configuration du module Go
├── README.md      # 📖 Ce que tu lis maintenant
└── mini-crm.exe   # 🚀 Ton application compilée
```


