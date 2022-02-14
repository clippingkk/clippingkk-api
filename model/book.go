package model

import (
	"context"
	"encoding/json"
	"errors"
	"io/ioutil"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/clippingkk/clippingkk-api/db"
	"github.com/lib/pq"
	"github.com/sirupsen/logrus"
)

type Book struct {
	ID          int       `json:"id"`
	Rating      float32   `json:"rating" db:"rating"`
	Author      string    `json:"author" db:"author"`
	Pubdate     time.Time `json:"pubdate" db:"pubdate"`
	OriginTitle string    `json:"originTitle" db:"origin_title"`
	Image       string    `json:"image" db:"image"`
	DoubanID    string    `json:"doubanId" db:"douban_id"`
	Title       string    `json:"title" db:"title"`
	URL         string    `json:"url" db:"url"`
	AuthorIntro string    `json:"authorIntro" db:"author_intro" pg:"author_intro"`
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
	ID          string          `json:"id"`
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
	Search(doubanID string) (Book, error)
	Fetch(title string) (*doubanBook, string, error)
	Save(dbBook *doubanBook, raw string) (*Book, error)
	Load(doubanID string) (*doubanBook, string, error)
	Top(limit uint8) (*[]Book, error)
	GetNoImages() ([]string, error)
}

type bookService struct {
	fetchLockKey string
}

func NewBookService() BookService {
	return &bookService{
		fetchLockKey: "fetchDoubanAPI",
	}
}

func (b bookService) Search(doubanID string) (Book, error) {
	logrus.Println("search book: ", doubanID)
	var book Book
	err := db.DB.Get(&book, "SELECT * FROM books WHERE douban_id = $1 LIMIT 1", doubanID)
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
			logrus.Println("parse date error", yerr, merr, derr)
		}
	}

	rating, err := strconv.ParseFloat(dbBook.Rating.Average, 32)
	if err != nil {
		logrus.Errorln(err)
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

	_, err = db.DB.NamedExec(
		"INSERT INTO books(rating, author, pubdate, origin_title, image, douban_id, title, url, author_intro, summary, raw) VALUES(:rating, :author, :pubdate, :origin_title, :image, :douban_id, :title, :url, :author_intro, :summary, :raw) RETURNING id",
		book,
	)

	return book, err

}

func (b bookService) requestDouban(req *http.Request, wanted interface{}) (string, error) {
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.97 Safari/537.36")
	req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,image/webp,image/apng,*/*;q=0.8,application/signed-exchange;v=b3;q=0.9")
	req.Header.Set("Accept-Language", "en,zh;q=0.9,zh-CN;q=0.8,zh-TW;q=0.7")
	req.Header.Set("Sec-Fetch-User", "?1")
	req.Header.Set("Sec-Fetch-Site", "none")
	req.Header.Set("Sec-Fetch-Mode", "navigate")
	req.Header.Set("Sec-Fetch-Dest", "document")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}

	resStr, err := ioutil.ReadAll(res.Body)
	defer res.Body.Close()

	if err != nil {
		return "", err
	}
	if err := json.Unmarshal(resStr, wanted); err != nil {
		return string(resStr), err
	}

	return string(resStr), nil
}

func (b bookService) Fetch(title string) (*doubanBook, string, error) {
	requestUrl, _ := url.Parse("https://api.douban.com/v2/book/search")
	requestParam := url.Values{}
	requestParam.Add("q", title)
	requestParam.Add("start", "0")
	requestParam.Add("count", "1")
	requestParam.Add("apiKey", "0b2bdeda43b5688921839c8ecb20399b")
	requestUrl.RawQuery = requestParam.Encode()

	req, err := http.NewRequest(http.MethodGet, requestUrl.String(), nil)
	if err != nil {
		return nil, "", err
	}
	var result doubanBookResponse
	raw, err := b.requestDouban(req, &result)

	if err != nil {
		return nil, raw, err
	}

	if len(result.Books) == 0 {
		return nil, "", errors.New("book not found: " + title)
	}

	return result.Books[0], raw, nil
}

func (b bookService) Load(doubanID string) (*doubanBook, string, error) {
	req, err := http.NewRequest(http.MethodGet, "https://api.douban.com/v2/book/"+doubanID+"?apiKey=0b2bdeda43b5688921839c8ecb20399b", nil)
	if err != nil {
		return nil, "", err
	}
	var result doubanBook

	raw, err := b.requestDouban(req, &result)
	if err != nil {
		return nil, raw, err
	}

	return &result, raw, nil
}

type top10bookWithCount struct {
	BookID string `db:"book_id"`
	Count  int    `db:"c"`
}

func (b bookService) Top(limit uint8) (*[]Book, error) {
	if limit > uint8(50) {
		return nil, errors.New("invalid limit size")
	}

	top10bookIDs := make([]top10bookWithCount, 0)
	bookIDs := make([]string, 0)

	if err := db.DB.Select(
		&top10bookIDs,
		"select book_id, count(*) as c from clippings where book_id != '0' group by book_id order by c desc limit $1",
		limit,
	); err != nil {
		return nil, err
	}

	for _, b := range top10bookIDs {
		bookIDs = append(bookIDs, b.BookID)
		// bookIDs = append(bookIDs, fmt.Sprintf("douban_id = '%s'", b.BookID))
	}

	books := make([]Book, 0)

	if err := db.DB.Select(&books, "select * from books where douban_id = ANY($1)", pq.Array(bookIDs)); err != nil {
		return nil, err
	}

	return &books, nil
}

func FetchTopBooks(limit int) ([]string, error) {
	top10bookIDs := make([]top10bookWithCount, 0)

	result := make([]string, 0)

	err := conn.Model(&Clipping{}).
		Where("book_id != ?", "0").
		Order("c DESC").
		Limit(limit).
		Group("book_id").
		Select("book_id", "count(*) as c").
		Scan(&top10bookIDs).
		Error

	if err != nil {
		return result, err
	}

	for _, b := range top10bookIDs {
		result = append(result, b.BookID)
	}

	return result, nil
}

// GetNoImages()
// 返回值是 douban_id
func (b bookService) GetNoImages() (result []string, err error) {
	err = db.DB.Select(&result, "SELECT douban_id FROM books WHERE image NOT LIKE $1 and douban_id != '' and douban_id != '0' limit 300", "clippingkk%")
	return
}

func FetchBookIDBy(userID, limit, offset int) (bookIDs []string, err error) {
	err = conn.
		Model(&Clipping{}).
		Distinct("book_id").
		Where("book_id NOT IN (?)", []string{"", "0"}).
		Where("created_by = ?", userID).
		Where("deleted_at IS NULL").
		Limit(limit).
		Offset(offset).
		Pluck("book_id", &bookIDs).
		Error
	return
}

type bookIDWithLastTime struct {
	BookID string    `gorm:"column:book_id"`
	LastAt time.Time `gorm:"column:created_at"`
}

func FetchBookIDWithLastTimeBy(
	userID int,
	start, end time.Time,
) (result []bookIDWithLastTime, err error) {
	stat := conn.
		Model(&Clipping{}).
		Where("deleted_at IS NULL").
		Where("book_id NOT IN (?)", []string{"", "0"}).
		Where("created_by = ?", userID)

	if !start.IsZero() && !end.IsZero() {
		stat = stat.Where("created_at BETWEEN ? AND ?", start, end)
	}

	err = stat.
		Select("distinct on (book_id) book_id, created_at").
		Order("book_id, created_at desc").
		Find(&result).
		Error
	sort.Slice(result, func(i, j int) bool {
		return result[i].LastAt.After(result[j].LastAt)
	})
	return
}

func FetchClippingsCountByBook(ctx context.Context, userID int, doubanBookID string, visible *bool) (int, error) {
	stat := conn.
		WithContext(ctx).
		Debug().
		Model(&Clipping{}).
		Where("deleted_at IS NULL").
		Where("created_by = ?", userID).
		Where("book_id = ?", doubanBookID)
	if visible != nil {
		stat = stat.Where("visible = ?", *visible)
	}

	var count int64
	err := stat.Count(&count).Error
	return int(count), err
}

func FetchClippingsByBook(ctx context.Context, userID int, doubanBookID string, limit, offset int, visible *bool) ([]Clipping, error) {
	result := make([]Clipping, 0)

	stat := conn.
		WithContext(ctx).
		Where("deleted_at IS NULL").
		Where("created_by = ?", userID).
		Where("book_id = ?", doubanBookID)

	if visible != nil {
		stat = stat.Where("visible = ?", *visible)
	}

	err := stat.
		Order("id DESC").
		Limit(limit).
		Offset(offset).
		Find(&result).
		Error
	return result, err
}

func (b Book) Load() error {
	return conn.Where("douban_id = ?", b.DoubanID).Find(&b).Error
}
