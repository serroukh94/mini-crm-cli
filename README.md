# 📱 Mini-CRM en Go

Bienvenue dans ton premier projet Go ! 🎉

Ce Mini-CRM (gestionnaire de contacts) te permet d'apprendre Go en créant une application pratique et interactive.

## 🚀 Ce que tu peux faire

- 📝 **Ajouter des contacts** avec leur nom et email
- 📋 **Voir tous tes contacts** dans un joli tableau
- ✏️ **Modifier** les infos d'un contact existant
- 🗑️ **Supprimer** un contact (avec confirmation pour éviter les erreurs !)
- ⚡ **Ajouter rapidement** un contact en ligne de commande
- 🔄 **Menu interactif** qui reste ouvert jusqu'à ce que tu quittes

## 🛠️ Comment démarrer

### Option 1 : Lancer directement
```bash
go run main.go
```

### Option 2 : Compiler puis exécuter
```bash
# Compiler l'application
go build -o mini-crm.exe main.go

# Lancer l'application
.\mini-crm.exe
```

### Option 3 : Ajouter un contact rapidement
```bash
# Ajouter sans passer par le menu
go run main.go -nom "Jean Dupont" -email "jean.dupont@email.com"

# Ou avec l'exécutable
.\mini-crm.exe -nom "Marie Martin" -email "marie.martin@email.com"
```

## 🧪 Commandes pour tester toutes les fonctionnalités

### Test 1 : Ajouter des contacts via les flags
```bash
.\mini-crm.exe -nom "Pierre Durand" -email "pierre.durand@email.com"
.\mini-crm.exe -nom "Sophie Dubois" -email "sophie.dubois@email.com"
.\mini-crm.exe -nom "Lucas Martin" -email "lucas.martin@email.com"
```

### Test 2 : Menu interactif complet (copie-colle cette commande)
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


