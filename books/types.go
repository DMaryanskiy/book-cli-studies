package books

type Book struct {
	Id       int    `json:"id"`
	Title    string `json:"title"`
	Author   string `json:"author"`
	Price    int    `json:"price"`
	ImageURL string `json:"image_url"`
}
