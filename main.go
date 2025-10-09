package main

import (
	"flag"
	"log"
	"os"
	"study/book-cli-studies/books"
)

func main() {
	// Define CRUD flagsets
	getFlagSet := flag.NewFlagSet("get", flag.ExitOnError)
	addFlagSet := flag.NewFlagSet("add", flag.ExitOnError)
	updateFlagSet := flag.NewFlagSet("update", flag.ExitOnError)
	deleteFlagSet := flag.NewFlagSet("delete", flag.ExitOnError)

	args := os.Args
	if len(args) < 2 {
		log.Fatal("Command arguments must not be empty")
	}

	all_books := books.ParseJSONFile()

	switch args[1] {
	case "get":
		allPtr := getFlagSet.Bool("all", false, "return all books")
		idPtr := getFlagSet.Int("id", 0, "id of searchable book")

		getFlagSet.Parse(args[2:])

		if *allPtr {
			books.GetAllJSON(all_books)
		}
		if *idPtr != 0 {
			books.GetByIDJSON(all_books, *idPtr)
		}
	case "add":
		idPtr := addFlagSet.Int("id", 0, "id of a new book")
		titlePtr := addFlagSet.String("title", "", "title of a new book")
		authorPtr := addFlagSet.String("author", "", "author of a new book")
		pricePtr := addFlagSet.Int("price", 0, "price of a new book")
		imageURLPtr := addFlagSet.String("image_url", "", "cover url of a new book")

		addFlagSet.Parse(args[2:])

		books.AddNewBookJSON(all_books, *idPtr, *titlePtr, *authorPtr, *pricePtr, *imageURLPtr)
	case "update":
		idPtr := updateFlagSet.Int("id", 0, "id of a updatable book")
		titlePtr := updateFlagSet.String("title", "", "title of a updatable book")
		authorPtr := updateFlagSet.String("author", "", "author of a updatable book")
		pricePtr := updateFlagSet.Int("price", 0, "price of a updatable book")
		imageURLPtr := updateFlagSet.String("image_url", "", "cover url of a updatable book")

		updateFlagSet.Parse(args[2:])

		books.UpdateBookByIDJSON(all_books, *idPtr, *titlePtr, *authorPtr, *pricePtr, *imageURLPtr)
	case "delete":
		idPtr := deleteFlagSet.Int("id", 0, "id of a removable book")

		deleteFlagSet.Parse(args[2:])

		books.DeleteBookByIDJSON(all_books, *idPtr)
	}
}
