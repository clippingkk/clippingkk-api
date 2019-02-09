package model

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"git.annatarhe.com/kindle-viewer/clippingkk-api/db"
)

type Book struct {
	ID          int
	Rating      float32   `json:"rating" db:"rating"`
	Author      string    `json:"author" db:"author"`
	Pubdate     time.Time `json:"pubdate" db:"pubdate"`
	OriginTitle string    `json:"originTitle" db:"origin_title"`
	Image       string    `json:"image" db:"image"`
	DoubanID    string    `json:"doubanId" db:"douban_id"`
	Title       string    `json:"title" db:"title"`
	URL         string    `json:"url" db:"url"`
	AuthorIntro string    `json:"authorIntro" db:"author_intro"`
	Summary     string    `json:"summary" db:"summary"`
	Raw         string    `json:"-" db:"raw"`
}

type doubanRating struct {
	Max       int    `json:"max"`
	NumRaters int    `json:"numRaters`
	Average   string `json:"average"`
	Min       int    `json:"min"`
}

type doubanTag struct {
	Count int    `json:"count"`
	Name  string `json:"name"`
	Title string `json:"title"`
}
type doubanBookImage struct {
	Small  string `json:"small"`
	Large  string `json:"large"`
	Medium string `json:"medium"`
}

type doubanSeries struct {
	ID    string `json:"id"`
	Title string `json:"title"`
}

type doubanBook struct {
	ID          string
	Rating      doubanRating    `json:"rating" db:"rating"`
	SubTitle    string          `json:"subTitle"`
	Author      []string        `json:"author" db:"author"`
	Pubdate     string          `json:"pubdate" db:"pubdate"`
	Tags        []doubanTag     `json:"tags"`
	OriginTitle string          `json:"origin_title" db:"origin_title"`
	Image       string          `json:"image" db:"image"`
	DoubanID    string          `json:"doubanId" db:"douban_id"`
	Title       string          `json:"title" db:"title"`
	URL         string          `json:"url" db:"url"`
	Binding     string          `json:"binding"`
	Translator  []string        `json:"translator"`
	Catelog     string          `json:"catelog"`
	Pages       string          `json:"pages"`
	Images      doubanBookImage `json:"images"`
	Alt         string          `json:"alt"`
	Publisher   string          `json:"publisher"`
	Isbn10      string          `json:"isbn10"`
	Isbn13      string          `json:"isbn13"`
	AltTitle    string          `json:"alt_title"`
	AuthorIntro string          `json:"author_intro" db:"author_intro"`
	Series      doubanSeries    `json:"series"`
	Summary     string          `json:"summary" db:"summary"`
	Price       string          `json:"price"`
}

type doubanBookResponse struct {
	Start int           `json:"start"`
	Count int           `json:"count"`
	Total int           `json:"total"`
	Books []*doubanBook `json:"books"`
}

type BookService interface {
	Search(title string) (Book, error)
	Fetch(title string) (*doubanBook, string, error)
	Save(dbBook *doubanBook, raw string) (*Book, error)
}

type bookService struct{}

func NewBookService() BookService {
	return &bookService{}
}

func (b bookService) Search(title string) (Book, error) {
	var book Book
	err := db.DB.Get(&book, "SELECT * FROM books WHERE title LIKE $1 LIMIT 1", "%"+title+"%")
	return book, err
}

func (b bookService) Save(dbBook *doubanBook, raw string) (*Book, error) {

	dateArray := strings.Split(dbBook.Pubdate, "-")

	pubdate := time.Now()

	if len(dateArray) > 2 {
		year, yerr := strconv.Atoi(dateArray[0])
		month, merr := strconv.Atoi(dateArray[1])
		day, derr := strconv.Atoi(dateArray[2])
		if yerr == nil && merr == nil && derr == nil {
			pubdate = time.Date(year, time.Month(month), day, 0, 0, 0, 0, time.UTC)
		} else {
			log.Println("parse date error", yerr, merr, derr)
		}
	}

	rating, err := strconv.ParseFloat(dbBook.Rating.Average, 32)
	if err != nil {
		log.Println(err)
		rating = 0.0
	}

	book := &Book{
		Rating:      float32(rating),
		Author:      strings.Join(dbBook.Author, ", "),
		Pubdate:     pubdate,
		OriginTitle: dbBook.OriginTitle,
		Image:       dbBook.Image,
		DoubanID:    dbBook.ID,
		Title:       dbBook.Title,
		URL:         dbBook.URL,
		AuthorIntro: dbBook.AuthorIntro,
		Summary:     dbBook.Summary,
		Raw:         raw,
	}

	log.Println("book", book)

	_, err = db.DB.NamedExec(
		"INSERT INTO books(rating, author, pubdate, origin_title, image, douban_id, title, url, author_intro, summary, raw) VALUES(:rating, :author, :pubdate, :origin_title, :image, :douban_id, :title, :url, :author_intro, :summary, :raw) RETURNING id",
		book,
	)

	return book, err

	// result, err := db.DB.Exec(
	// 	"INSERT INTO books(rating, author, pubdate, origin_title, image, douban_id, title, url, author_intro, summary, raw) VALUES($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, to_json($11)) RETURNING id",
	// 	dbBook.Rating.Average,
	// 	strings.Join(dbBook.Author, ", "),
	// 	dbBook.Pubdate,
	// 	dbBook.OriginTitle,
	// 	dbBook.Image,
	// 	dbBook.ID,
	// 	dbBook.Title,
	// 	dbBook.URL,
	// 	dbBook.AuthorIntro,
	// 	dbBook.Summary,
	// 	&dbBook,
	// )

}

func (b bookService) Fetch(title string) (*doubanBook, string, error) {
	res, err := http.Get(fmt.Sprintf("https://api.douban.com/v2/book/search?q=%s&start=0&count=1", title))
	if err != nil {
		return nil, "", err
	}

	resStr, err := ioutil.ReadAll(res.Body)
	defer res.Body.Close()

	if err != nil {
		return nil, "", err
	}
	var result doubanBookResponse

	if err := json.Unmarshal(resStr, &result); err != nil {
		return nil, "", err
	}

	return result.Books[0], string(resStr), nil
}
