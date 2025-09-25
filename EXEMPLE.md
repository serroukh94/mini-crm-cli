# Exemple d'utilisation du Mini-CRM

## Session d'exemple

Voici un exemple complet d'utilisation du Mini-CRM :

### 1. Démarrage de l'application
```
go run main.go
```

### 2. Menu principal affiché
```
=== MINI-CRM ===
1. Ajouter un contact
2. Lister tous les contacts
3. Supprimer un contact
4. Mettre à jour un contact
5. Quitter
Choisissez une option (1-5):
```

### 3. Ajout de contacts (choix 1)
```
Choisissez une option (1-5): 1

=== Ajouter un contact ===
Nom: Jean Dupont
Email: jean.dupont@email.com
Contact ajouté avec succès ! ID: 1
```

```
Choisissez une option (1-5): 1

=== Ajouter un contact ===
Nom: Marie Martin
Email: marie.martin@email.com
Contact ajouté avec succès ! ID: 2
```

### 4. Liste des contacts (choix 2)
```
Choisissez une option (1-5): 2

=== Liste des contacts ===
ID    Nom                  Email                        
-------------------------------------------------------
1     Jean Dupont          jean.dupont@email.com        
2     Marie Martin         marie.martin@email.com       

Total: 2 contact(s)
```

### 5. Mise à jour d'un contact (choix 4)
```
Choisissez une option (1-5): 4

=== Mettre à jour un contact ===
ID    Nom                  Email                        
-------------------------------------------------------
1     Jean Dupont          jean.dupont@email.com        
2     Marie Martin         marie.martin@email.com       

Total: 2 contact(s)

Entrez l'ID du contact à mettre à jour: 1

Contact actuel: Jean Dupont (jean.dupont@email.com)
Nouveau nom (ou Entrée pour garder 'Jean Dupont'): Jean DUPONT
Nouvel email (ou Entrée pour garder 'jean.dupont@email.com'): j.dupont@entreprise.com
Contact mis à jour avec succès !
Nouveau contact: Jean DUPONT (j.dupont@entreprise.com)
```

### 6. Suppression d'un contact (choix 3)
```
Choisissez une option (1-5): 3

=== Supprimer un contact ===
ID    Nom                  Email                        
-------------------------------------------------------
1     Jean DUPONT          j.dupont@entreprise.com      
2     Marie Martin         marie.martin@email.com       

Total: 2 contact(s)

Entrez l'ID du contact à supprimer: 2
Êtes-vous sûr de vouloir supprimer le contact 'Marie Martin' ? (o/n): o
Contact 'Marie Martin' supprimé avec succès !
```

### 7. Vérification de la suppression
```
Choisissez une option (1-5): 2

=== Liste des contacts ===
ID    Nom                  Email                        
-------------------------------------------------------
1     Jean DUPONT          j.dupont@entreprise.com      

Total: 1 contact(s)
```

### 8. Sortie de l'application (choix 5)
```
Choisissez une option (1-5): 5
Au revoir !
```

## Utilisation avec les flags

### Ajout direct en ligne de commande
```bash
# Ajouter un contact sans passer par le menu
go run main.go -nom "Pierre Durand" -email "pierre.durand@email.com"
# Sortie: Contact ajouté avec succès ! ID: 1
```

### Aide sur les flags
```bash
go run main.go -help
# Affiche l'aide sur les flags disponibles
```

## Gestion des erreurs

### ID invalide lors de la suppression
```
Entrez l'ID du contact à supprimer: abc
ID invalide: strconv.Atoi: parsing "abc": invalid syntax
```

### Contact inexistant
```
Entrez l'ID du contact à supprimer: 999
Aucun contact trouvé avec l'ID 999
```

### Champs vides lors de l'ajout
```
=== Ajouter un contact ===
Nom: 
Le nom ne peut pas être vide
```

### Liste vide
```
=== Liste des contacts ===
Aucun contact trouvé.
```
