package model

import (
	"encoding/json"
	"errors"
	"io/ioutil"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/bsm/redislock"
	"github.com/clippingkk/clippingkk-api/db"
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
		logrus.Println(err)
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

func (b bookService) Fetch(title string) (*doubanBook, string, error) {
	requestUrl, _ := url.Parse("https://api.douban.com/v2/book/search")
	requestParam := url.Values{}
	requestParam.Add("q", title)
	requestParam.Add("start", "0")
	requestParam.Add("count", "1")
	requestParam.Add("apiKey", "0b2bdeda43b5688921839c8ecb20399b")
	requestUrl.RawQuery = requestParam.Encode()

	logrus.Println("request douban api", requestUrl.String())

	// 由于豆瓣 api 有 rate limit, 所以这里加锁
	lock := redislock.New(db.Redis)
	locker, err := lock.Obtain(b.fetchLockKey, time.Second, nil)
	if err != nil {
		return nil, "", err
	}

	defer locker.Release()

	req, err := http.NewRequest(http.MethodGet, requestUrl.String(), nil)
	if err != nil {
		return nil, "", err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.97 Safari/537.36")
	req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,image/webp,image/apng,*/*;q=0.8,application/signed-exchange;v=b3;q=0.9")
	req.Header.Set("Accept-Language", "en,zh;q=0.9,zh-CN;q=0.8,zh-TW;q=0.7")
	req.Header.Set("Sec-Fetch-User", "?1")
	req.Header.Set("Sec-Fetch-Site", "none")
	req.Header.Set("Sec-Fetch-Mode", "navigate")
	req.Header.Set("Sec-Fetch-Dest", "document")
	res, err := http.DefaultClient.Do(req)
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
		return nil, string(resStr), err
	}

	if len(result.Books) == 0 {
		return nil, "", errors.New("book not found: " + title)
	}

	return result.Books[0], string(resStr), nil
}

func (b bookService) Load(doubanID string) (*doubanBook, string, error) {
	lock := redislock.New(db.Redis)

	locker, err := lock.Obtain(b.fetchLockKey, time.Second, nil)
	if err != nil {
		return nil, "", err
	}

	defer locker.Release()

	req, err := http.NewRequest(http.MethodGet, "https://api.douban.com/v2/book/"+doubanID+"?apiKey=0b2bdeda43b5688921839c8ecb20399b", nil)
	if err != nil {
		return nil, "", err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.97 Safari/537.36")
	req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,image/webp,image/apng,*/*;q=0.8,application/signed-exchange;v=b3;q=0.9")
	req.Header.Set("Accept-Language", "en,zh;q=0.9,zh-CN;q=0.8,zh-TW;q=0.7")
	req.Header.Set("Sec-Fetch-User", "?1")
	req.Header.Set("Sec-Fetch-Site", "none")
	req.Header.Set("Sec-Fetch-Mode", "navigate")
	req.Header.Set("Sec-Fetch-Dest", "document")
	res, err := http.DefaultClient.Do(req)

	if err != nil {
		return nil, "", err
	}

	resStr, err := ioutil.ReadAll(res.Body)
	defer res.Body.Close()

	if err != nil {
		return nil, "", err
	}

	var result doubanBook

	if err := json.Unmarshal(resStr, &result); err != nil {
		return nil, "", err
	}

	return &result, string(resStr), nil
}
