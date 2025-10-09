# book-cli-studies
Book CLI CRUD inspired by https://github.com/akilans/golang-mini-projects/tree/main/01-bookstore-cli-flag-json

## Usage

```
go build .

./book-cli-studies add --id 7 --title test --author test --price 5 --image_url test

./book-cli-studies update --id 7 --title new --author new --price 7 --image_url new 

./book-cli-studies delete --id 7

./book-cli-studies get --id 1

/book-cli-studies get --all

```
