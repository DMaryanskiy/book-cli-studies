// Commands for interactions with JSON
package books

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"slices"
)

func ParseJSONFile() []Book {
	books := []Book{}

	data, err := os.ReadFile("books.json")
	if err != nil {
		log.Fatalf("Failed to read JSON: %v", err)
	}

	err = json.Unmarshal(data, &books)
	if err != nil {
		log.Fatalf("Failed to unmarshal JSON: %v", err)
	}

	return books
}

func WriteJSONToFile(books []Book) {
	booksJSON, err := json.MarshalIndent(books, "", "	")
	if err != nil {
		log.Fatalf("Failed to marshal JSON: %v", err)
	}
	err = os.WriteFile("books.json", booksJSON, 0644)
	if err != nil {
		log.Fatalf("Failed to write new book to file: %v", err)
	}
}

func GetAllJSON(books []Book) {
	fmt.Println("Id \t Title \t Author \t Price \t Image URL")
	for _, book := range books {
		fmt.Printf("%v \t %v \t %v \t %v \t %v\n", book.Id, book.Title, book.Author, book.Price, book.ImageURL)
	}
}

func GetByIDJSON(books []Book, id int) {
	fmt.Println("Id \t Title \t Author \t Price \t Image URL")
	for _, book := range books {
		if book.Id == id {
			fmt.Printf("%v \t %v \t %v \t %v \t %v\n", book.Id, book.Title, book.Author, book.Price, book.ImageURL)
		}
	}
}

func AddNewBookJSON(books []Book, id int, title, author string, price int, imageURL string) {
	books = append(books, Book{
		Id:       id,
		Title:    title,
		Author:   author,
		Price:    price,
		ImageURL: imageURL,
	})

	WriteJSONToFile(books)
}

func DeleteBookByIDJSON(books []Book, id int) {
	books = slices.DeleteFunc(books, func(b Book) bool {return b.Id == id})

	WriteJSONToFile(books)
}

func UpdateBookByIDJSON(books []Book, id int, title, author string, price int, imageURL string) {
	for idx, book := range books {
		if book.Id == id {
			books[idx].Title = title
			books[idx].Author = author
			books[idx].Price = price
			books[idx].ImageURL = imageURL
			break
		}
	}

	WriteJSONToFile(books)
}
