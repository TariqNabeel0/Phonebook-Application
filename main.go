package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"
)

// Contact represents a single phonebook entry
type Contact struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Phone string `json:"phone"`
	Email string `json:"email"`
}

// Phonebook manages the collection of contacts and file persistence
type Phonebook struct {
	contacts []Contact
	filePath string
}

// NewPhonebook initializes a new Phonebook and loads existing data
func NewPhonebook(filePath string) *Phonebook {
	pb := &Phonebook{
		contacts: []Contact{},
		filePath: filePath,
	}
	pb.load()
	return pb
}

// load reads the contacts from the JSON file into memory
func (pb *Phonebook) load() {
	if _, err := os.Stat(pb.filePath); os.IsNotExist(err) {
		return // File doesn't exist yet, start fresh
	}

	data, err := os.ReadFile(pb.filePath)
	if err != nil {
		fmt.Printf("Error reading file: %v\n", err)
		return
	}

	if len(data) > 0 {
		err = json.Unmarshal(data, &pb.contacts)
		if err != nil {
			fmt.Printf("Error parsing file: %v\n", err)
		}
	}
}

// save writes the in-memory contacts to the JSON file
func (pb *Phonebook) save() {
	data, err := json.MarshalIndent(pb.contacts, "", "  ")
	if err != nil {
		fmt.Printf("Error preparing data for save: %v\n", err)
		return
	}

	err = os.WriteFile(pb.filePath, data, 0644)
	if err != nil {
		fmt.Printf("Error saving to file: %v\n", err)
	}
}

func (pb *Phonebook) AddContact(name, phone, email string) string {
	id := fmt.Sprintf("%d", time.Now().UnixNano())
	contact := Contact{ID: id, Name: name, Phone: phone, Email: email}
	pb.contacts = append(pb.contacts, contact)
	pb.save()
	return id
}

func (pb *Phonebook) ListContacts() []Contact {
	return pb.contacts
}

func (pb *Phonebook) SearchContacts(query string) []Contact {
	var results []Contact
	query = strings.ToLower(query)
	for _, c := range pb.contacts {
		if strings.Contains(strings.ToLower(c.Name), query) || strings.Contains(c.Phone, query) {
			results = append(results, c)
		}
	}
	return results
}

func (pb *Phonebook) UpdateContact(id, name, phone, email string) bool {
	for i, c := range pb.contacts {
		if c.ID == id {
			if name != "" {
				pb.contacts[i].Name = name
			}
			if phone != "" {
				pb.contacts[i].Phone = phone
			}
			if email != "" {
				pb.contacts[i].Email = email
			}
			pb.save()
			return true
		}
	}
	return false
}

func (pb *Phonebook) DeleteContact(id string) bool {
	for i, c := range pb.contacts {
		if c.ID == id {
			// Remove element from slice
			pb.contacts = append(pb.contacts[:i], pb.contacts[i+1:]...)
			pb.save()
			return true
		}
	}
	return false
}

// --- CLI Presentation Layer ---

func main() {
	pb := NewPhonebook("contacts.json")
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Println("\n--- Phonebook Menu ---")
		fmt.Println("1. Add Contact")
		fmt.Println("2. View All Contacts")
		fmt.Println("3. Search Contact")
		fmt.Println("4. Update Contact")
		fmt.Println("5. Delete Contact")
		fmt.Println("6. Exit")
		fmt.Print("Choose an option: ")

		scanner.Scan()
		choice := strings.TrimSpace(scanner.Text())

		switch choice {
		case "1":
			fmt.Print("Enter Name: ")
			scanner.Scan()
			name := scanner.Text()

			fmt.Print("Enter Phone: ")
			scanner.Scan()
			phone := scanner.Text()

			fmt.Print("Enter Email: ")
			scanner.Scan()
			email := scanner.Text()

			pb.AddContact(name, phone, email)
			fmt.Println("Contact added successfully!")

		case "2":
			contacts := pb.ListContacts()
			if len(contacts) == 0 {
				fmt.Println("No contacts found.")
				continue
			}
			fmt.Println("\n--- Saved Contacts ---")
			for _, c := range contacts {
				fmt.Printf("ID: %s | Name: %s | Phone: %s | Email: %s\n", c.ID, c.Name, c.Phone, c.Email)
			}

		case "3":
			fmt.Print("Enter name or phone to search: ")
			scanner.Scan()
			query := scanner.Text()
			results := pb.SearchContacts(query)

			if len(results) == 0 {
				fmt.Println("No contacts matched your search.")
			} else {
				fmt.Println("\n--- Search Results ---")
				for _, c := range results {
					fmt.Printf("ID: %s | Name: %s | Phone: %s | Email: %s\n", c.ID, c.Name, c.Phone, c.Email)
				}
			}

		case "4":
			fmt.Print("Enter the ID of the contact to update: ")
			scanner.Scan()
			id := scanner.Text()

			fmt.Println("Enter new details (leave blank to keep current):")
			fmt.Print("New Name: ")
			scanner.Scan()
			name := scanner.Text()

			fmt.Print("New Phone: ")
			scanner.Scan()
			phone := scanner.Text()

			fmt.Print("New Email: ")
			scanner.Scan()
			email := scanner.Text()

			if pb.UpdateContact(id, name, phone, email) {
				fmt.Println("Contact updated successfully!")
			} else {
				fmt.Println("Contact not found.")
			}

		case "5":
			fmt.Print("Enter the ID of the contact to delete: ")
			scanner.Scan()
			id := scanner.Text()

			if pb.DeleteContact(id) {
				fmt.Println("Contact deleted successfully!")
			} else {
				fmt.Println("Contact not found.")
			}

		case "6":
			fmt.Println("Exiting phonebook. Goodbye!")
			return

		default:
			fmt.Println("Invalid choice. Please enter a number between 1 and 6.")
		}
	}
}