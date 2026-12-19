package library

import (
	"bufio"
	"errors"
	"fmt"
	"strings"
)

type Book struct {
	ID         string
	Title      string
	Author     string
	IsBorrowed bool
}

type Library struct {
	Books map[string]Book
}

func NewLibrary() *Library {
	return &Library{Books: make(map[string]Book)}
}

func (l *Library) AddBook(b Book) error {
	if strings.TrimSpace(b.ID) == "" {
		return errors.New("book ID cannot be empty")
	}
	if _, exists := l.Books[b.ID]; exists {
		return fmt.Errorf("book with ID %s already exists", b.ID)
	}
	l.Books[b.ID] = b
	return nil
}

func (l *Library) BorrowBook(id string) error {
	b, exists := l.Books[id]
	if !exists {
		return fmt.Errorf("book %s not found", id)
	}
	if b.IsBorrowed {
		return fmt.Errorf("book %s is already borrowed", id)
	}
	b.IsBorrowed = true
	l.Books[id] = b
	return nil
}

func (l *Library) ReturnBook(id string) error {
	b, exists := l.Books[id]
	if !exists {
		return fmt.Errorf("book %s not found", id)
	}
	if !b.IsBorrowed {
		return fmt.Errorf("book %s is not borrowed", id)
	}
	b.IsBorrowed = false
	l.Books[id] = b
	return nil
}

func (l *Library) ListAvailableBooks() []Book {
	var available []Book
	for _, b := range l.Books {
		if !b.IsBorrowed {
			available = append(available, b)
		}
	}
	return available
}

func (l *Library) RunMenu(scanner *bufio.Scanner) {
	for {
		fmt.Println("\nLibrary")
		fmt.Println("1. Add book  2. Borrow  3. Return  4. List available  0. Back")
		fmt.Print("> ")
		if !scanner.Scan() {
			return
		}
		switch strings.TrimSpace(scanner.Text()) {
		case "1":
			fmt.Print("ID: ")
			scanner.Scan()
			id := strings.TrimSpace(scanner.Text())
			fmt.Print("Title: ")
			scanner.Scan()
			title := strings.TrimSpace(scanner.Text())
			fmt.Print("Author: ")
			scanner.Scan()
			author := strings.TrimSpace(scanner.Text())
			if err := l.AddBook(Book{ID: id, Title: title, Author: author}); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book added.")
			}
		case "2":
			fmt.Print("ID: ")
			scanner.Scan()
			if err := l.BorrowBook(strings.TrimSpace(scanner.Text())); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book borrowed.")
			}
		case "3":
			fmt.Print("ID: ")
			scanner.Scan()
			if err := l.ReturnBook(strings.TrimSpace(scanner.Text())); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book returned.")
			}
		case "4":
			books := l.ListAvailableBooks()
			if len(books) == 0 {
				fmt.Println("No available books.")
				continue
			}
			for _, b := range books {
				fmt.Printf("%s | %s by %s\n", b.ID, b.Title, b.Author)
			}
		case "0":
			return
		default:
			fmt.Println("Invalid option.")
		}
	}
}
