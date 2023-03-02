package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/field"
)

// Book holds the schema definition for the Book entity.
type Book struct {
	ent.Schema
}

type DoubanRating struct {
	Max       int    `json:"max"`
	NumRaters int    `json:"numRaters`
	Average   string `json:"average"`
	Min       int    `json:"min"`
}

type DoubanTag struct {
	Count int    `json:"count"`
	Name  string `json:"name"`
	Title string `json:"title"`
}
type DoubanBookImage struct {
	Small  string `json:"small"`
	Large  string `json:"large"`
	Medium string `json:"medium"`
}

type DoubanSeries struct {
	ID    string `json:"id"`
	Title string `json:"title"`
}
type DoubanBook struct {
	ID          string          `json:"id"`
	Rating      DoubanRating    `json:"rating" db:"rating"`
	SubTitle    string          `json:"subTitle"`
	Author      []string        `json:"author" db:"author"`
	Pubdate     string          `json:"pubdate" db:"pubdate"`
	Tags        []DoubanTag     `json:"tags"`
	OriginTitle string          `json:"origin_title" db:"origin_title"`
	Image       string          `json:"image" db:"image"`
	DoubanID    string          `json:"doubanId" db:"douban_id"`
	Title       string          `json:"title" db:"title"`
	URL         string          `json:"url" db:"url"`
	Binding     string          `json:"binding"`
	Translator  []string        `json:"translator"`
	Catelog     string          `json:"catelog"`
	Pages       string          `json:"pages"`
	Images      DoubanBookImage `json:"images"`
	Alt         string          `json:"alt"`
	Publisher   string          `json:"publisher"`
	Isbn10      string          `json:"isbn10"`
	Isbn13      string          `json:"isbn13"`
	AltTitle    string          `json:"alt_title"`
	AuthorIntro string          `json:"author_intro" db:"author_intro"`
	Series      DoubanSeries    `json:"series"`
	Summary     string          `json:"summary" db:"summary"`
	Price       string          `json:"price"`
}

// Fields of the Book.
func (Book) Fields() []ent.Field {
	return nil
	return []ent.Field{
		field.Float("rating").Default(0.0),
		field.String("author").Default(""),
		field.Time("pubdate").Default(time.Now),
		field.String("originTitle").Default("").StorageKey("origin_title"),
		field.String("image").Default(""),
		field.String("doubanId").Default("").StorageKey("douban_id"),
		field.String("title").Default(""),
		field.String("url").Default(""),
		field.Text("authorIntro").Default("").StorageKey("author_intro"),
		field.Text("summary").Default(""),
		field.JSON("raw", DoubanBook{}),
	}
}

// Edges of the Book.
func (Book) Edges() []ent.Edge {
	return nil
}
