package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Contact représente un contact dans notre CRM
type Contact struct {
	ID    int
	Nom   string
	Email string
}

// Variable globale pour stocker les contacts
var contacts = make(map[int]Contact)
var nextID = 1

func main() {
	// Gestion des flags pour ajouter un contact en ligne de commande
	var nom = flag.String("nom", "", "Nom du contact")
	var email = flag.String("email", "", "Email du contact")
	flag.Parse()

	// Si des flags sont fournis, ajouter le contact et quitter
	if *nom != "" && *email != "" {
		contact := Contact{
			ID:    nextID,
			Nom:   *nom,
			Email: *email,
		}
		contacts[nextID] = contact
		fmt.Printf("Contact ajouté avec succès ! ID: %d\n", nextID)
		nextID++
		return
	}

	// Sinon, afficher le menu interactif
	showMenu()
}

// showMenu affiche le menu principal en boucle
func showMenu() {
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Println("\n=== MINI-CRM ===")
		fmt.Println("1. Ajouter un contact")
		fmt.Println("2. Lister tous les contacts")
		fmt.Println("3. Supprimer un contact")
		fmt.Println("4. Mettre à jour un contact")
		fmt.Println("5. Quitter")
		fmt.Print("Choisissez une option (1-5): ")

		if !scanner.Scan() {
			fmt.Println("Erreur de lecture")
			break
		}

		choice := strings.TrimSpace(scanner.Text())

		switch choice {
		case "1":
			ajouterContact(scanner)
		case "2":
			listerContacts()
		case "3":
			supprimerContact(scanner)
		case "4":
			mettreAJourContact(scanner)
		case "5":
			fmt.Println("Au revoir !")
			return
		default:
			fmt.Println("Option invalide. Veuillez choisir entre 1 et 5.")
		}
	}

	if err := scanner.Err(); err != nil {
		fmt.Printf("Erreur de lecture: %v\n", err)
	}
}

// ajouterContact ajoute un nouveau contact au CRM
func ajouterContact(scanner *bufio.Scanner) {
	fmt.Println("\n=== Ajouter un contact ===")
	
	// Saisie du nom
	fmt.Print("Nom: ")
	if !scanner.Scan() {
		fmt.Println("Erreur de lecture du nom")
		return
	}
	nom := strings.TrimSpace(scanner.Text())
	if nom == "" {
		fmt.Println("Le nom ne peut pas être vide")
		return
	}

	// Saisie de l'email
	fmt.Print("Email: ")
	if !scanner.Scan() {
		fmt.Println("Erreur de lecture de l'email")
		return
	}
	email := strings.TrimSpace(scanner.Text())
	if email == "" {
		fmt.Println("L'email ne peut pas être vide")
		return
	}

	// Création et ajout du contact
	contact := Contact{
		ID:    nextID,
		Nom:   nom,
		Email: email,
	}
	
	contacts[nextID] = contact
	fmt.Printf("Contact ajouté avec succès ! ID: %d\n", nextID)
	nextID++
}

// listerContacts affiche tous les contacts
func listerContacts() {
	fmt.Println("\n=== Liste des contacts ===")
	
	if len(contacts) == 0 {
		fmt.Println("Aucun contact trouvé.")
		return
	}

	fmt.Printf("%-5s %-20s %-30s\n", "ID", "Nom", "Email")
	fmt.Println(strings.Repeat("-", 55))
	
	for id, contact := range contacts {
		fmt.Printf("%-5d %-20s %-30s\n", id, contact.Nom, contact.Email)
	}
	
	fmt.Printf("\nTotal: %d contact(s)\n", len(contacts))
}

// supprimerContact supprime un contact par son ID
func supprimerContact(scanner *bufio.Scanner) {
	fmt.Println("\n=== Supprimer un contact ===")
	
	if len(contacts) == 0 {
		fmt.Println("Aucun contact à supprimer.")
		return
	}

	// Afficher les contacts existants
	listerContacts()
	
	fmt.Print("\nEntrez l'ID du contact à supprimer: ")
	if !scanner.Scan() {
		fmt.Println("Erreur de lecture de l'ID")
		return
	}

	idStr := strings.TrimSpace(scanner.Text())
	id, err := strconv.Atoi(idStr)
	if err != nil {
		fmt.Printf("ID invalide: %v\n", err)
		return
	}

	// Utilisation du "comma ok idiom" pour vérifier l'existence
	contact, exists := contacts[id]
	if !exists {
		fmt.Printf("Aucun contact trouvé avec l'ID %d\n", id)
		return
	}

	// Confirmation avant suppression
	fmt.Printf("Êtes-vous sûr de vouloir supprimer le contact '%s' ? (o/n): ", contact.Nom)
	if !scanner.Scan() {
		fmt.Println("Erreur de lecture de la confirmation")
		return
	}

	confirmation := strings.ToLower(strings.TrimSpace(scanner.Text()))
	if confirmation == "o" || confirmation == "oui" {
		delete(contacts, id)
		fmt.Printf("Contact '%s' supprimé avec succès !\n", contact.Nom)
	} else {
		fmt.Println("Suppression annulée.")
	}
}

// mettreAJourContact met à jour les informations d'un contact existant
func mettreAJourContact(scanner *bufio.Scanner) {
	fmt.Println("\n=== Mettre à jour un contact ===")
	
	if len(contacts) == 0 {
		fmt.Println("Aucun contact à mettre à jour.")
		return
	}

	// Afficher les contacts existants
	listerContacts()
	
	fmt.Print("\nEntrez l'ID du contact à mettre à jour: ")
	if !scanner.Scan() {
		fmt.Println("Erreur de lecture de l'ID")
		return
	}

	idStr := strings.TrimSpace(scanner.Text())
	id, err := strconv.Atoi(idStr)
	if err != nil {
		fmt.Printf("ID invalide: %v\n", err)
		return
	}

	// Vérifier l'existence du contact avec le comma ok idiom
	contact, exists := contacts[id]
	if !exists {
		fmt.Printf("Aucun contact trouvé avec l'ID %d\n", id)
		return
	}

	fmt.Printf("\nContact actuel: %s (%s)\n", contact.Nom, contact.Email)
	
	// Mise à jour du nom
	fmt.Printf("Nouveau nom (ou Entrée pour garder '%s'): ", contact.Nom)
	if !scanner.Scan() {
		fmt.Println("Erreur de lecture du nom")
		return
	}
	nouveauNom := strings.TrimSpace(scanner.Text())
	if nouveauNom == "" {
		nouveauNom = contact.Nom // Garder l'ancien nom
	}

	// Mise à jour de l'email
	fmt.Printf("Nouvel email (ou Entrée pour garder '%s'): ", contact.Email)
	if !scanner.Scan() {
		fmt.Println("Erreur de lecture de l'email")
		return
	}
	nouvelEmail := strings.TrimSpace(scanner.Text())
	if nouvelEmail == "" {
		nouvelEmail = contact.Email // Garder l'ancien email
	}

	// Mettre à jour le contact
	contactMisAJour := Contact{
		ID:    id,
		Nom:   nouveauNom,
		Email: nouvelEmail,
	}
	
	contacts[id] = contactMisAJour
	fmt.Printf("Contact mis à jour avec succès !\n")
	fmt.Printf("Nouveau contact: %s (%s)\n", contactMisAJour.Nom, contactMisAJour.Email)
}
