package model

import (
	"errors"
	"strings"
	"time"

	"github.com/bsm/redislock"
	"github.com/sirupsen/logrus"

	"github.com/clippingkk/clippingkk-api/db"
	"github.com/clippingkk/clippingkk-api/utils"
)

// Clipping is a book clipping item
type Clipping struct {
	ID      int64  `json:"id" db:"id"`
	Title   string `json:"title" db:"title"`
	Content string `json:"content" db:"content"`
	BookID  string `json:"bookId" db:"book_id"`
	PageAt  string `json:"pageAt" db:"page_at"`
	DataID  string `json:"dataId" db:"data_id"`
	// user id
	CreatedBy int64     `json:"createdBy" db:"created_by"`
	CreatedAt time.Time `json:"createdAt" db:"created_at"`
	UpdatedAt time.Time `json:"updatedAt" db:"updated_at"`
	Sequence  int       `json:"seq" db:"seq"`
}

type ClippingID = int64

type ClippingService interface {
	Create(clipping *Clipping) error
	Comments(uid int64, take, from int) ([]*Comment, error)
	HasCount(uid int64) (int, error)
	Load(c *Clipping) error
	// 根据书名，获取对应的 clippings
	ClippingsByBook(doubanID string, uid int64, take, from int) ([]*Clipping, error)
	AssocClippingsWithBook(doubanID string, clippingTitle string, uid int64) error
	HomelessBooks(offset int) ([]string, error)
}

type clippingService struct {
	lockKey string
}

func NewClippingService() ClippingService {
	return &clippingService{
		lockKey: "lock.createClippings",
	}
}

type existClipping struct {
	ID int64 `json:"id"`
}

func (s *clippingService) HasCount(uid int64) (int, error) {
	var count int

	if err := db.DB.Get(&count, "SELECT count(*) FROM clippings WHERE created_by=$1", uid); err != nil {
		return 0, err
	}

	return count, nil
}

func (s *clippingService) HomelessBooks(offset int) (result []string, err error) {
	err = db.DB.Select(&result, "select distinct(title) from clippings where book_id = '0' limit 20 OFFSET $1", offset)
	return
}

// Create a clipping
func (s *clippingService) Create(c *Clipping) error {
	if c.Content == "" || c.BookID == "" || c.PageAt == "" || c.CreatedBy == 0 {
		return errors.New("column should not be empty")
	}

	dataID := utils.Sha256Encode(c.Content + c.PageAt)

	var exist existClipping

	lock := redislock.New(db.Redis)

	locker, err := lock.Obtain(s.lockKey, time.Second, nil)
	if err != nil {
		return err
	}

	defer locker.Release()

	db.DB.Get(&exist, "SELECT id FROM clippings WHERE data_id=$1 AND created_by=$2", dataID, c.CreatedBy)

	if exist.ID != 0 {
		logrus.Println("already exist", dataID, exist.ID)
		return nil
	}

	var lastClipping Clipping

	tx, _ := db.DB.Beginx()
	if err := tx.Get(&lastClipping, "SELECT seq FROM clippings ORDER BY id DESC LIMIT 1 FOR UPDATE"); err != nil {
		logrus.Println("get last clipping data error", err)
		lastClipping = Clipping{
			Sequence: 0,
		}
	}
	if _, err := tx.Exec(
		"INSERT INTO clippings(title, content, book_id, page_at, created_by, data_id, seq, created_at) VALUES($1, $2, $3, $4, $5, $6, $7, $8) RETURNING id",
		strings.TrimSpace(c.Title), strings.TrimSpace(c.Content), c.BookID, c.PageAt, c.CreatedBy, dataID, lastClipping.Sequence+1, c.CreatedAt,
	); err != nil {
		logrus.Println("insert clipping data error", err, c)
		tx.Rollback()
		return err
	}

	logrus.Println("all passed")
	return tx.Commit()
}

func (s *clippingService) Load(c *Clipping) error {
	err := db.DB.Get(c, "SELECT id, title, content, book_id, page_at, data_id, created_by seq FROM clippings WHERE id=$1", c.ID)
	c.Title = utils.TrimChineseComma(c.Title)
	c.Content = utils.TrimChineseComma(c.Content)
	return err
}

// Comments will return a set of comment that belongs to this clipping
func (s *clippingService) Comments(clippingID int64, take, from int) ([]*Comment, error) {

	query := `
		SELECT comments.id, comments.created_by, comments.content, users.id, users.name, users.avatar
		FROM comments, users
		WHERE comments.belongs_to = $1 AND users.id = comments.created_by AND comments.enabled = TRUE
		LIMIT $2 OFFSET $3
	`

	rows, err := db.DB.Query(query, clippingID, take, from)
	if err != nil {
		return nil, err
	}

	comments := make([]*Comment, 0)

	for rows.Next() {
		var commentID, userID, commentCreatedBy int64
		var commentContent, userName, userAvatar string
		err := rows.Scan(&commentID, &commentCreatedBy, &commentContent, &userID, &userName, &userAvatar)
		if err != nil {
			return comments, err
		}
		user := User{
			ID:     userID,
			Name:   userName,
			Avatar: userAvatar,
		}

		comments = append(comments, &Comment{
			ID:        commentID,
			CreatedBy: commentCreatedBy,
			Content:   commentContent,
			Author:    user,
		})
	}

	return comments, nil
}

func (s *clippingService) ClippingsByBook(doubanID string, uid int64, take, from int) ([]*Clipping, error) {
	clippings := make([]*Clipping, 0)
	err := db.DB.Select(
		&clippings,
		"SELECT * FROM clippings WHERE created_by = $1 AND book_id = $2 ORDER BY id DESC LIMIT $3 OFFSET $4",
		uid,
		doubanID,
		take,
		from,
	)

	if err != nil {
		return clippings, err
	}

	for _, clipping := range clippings {
		clipping.Title = utils.TrimChineseComma(clipping.Title)
		clipping.Content = utils.TrimChineseComma(clipping.Content)
	}

	return clippings, nil
}

// AssocClippingsWithBook 链接 clippings title and douban id
func (s *clippingService) AssocClippingsWithBook(doubanID string, clippingTitle string, uid int64) error {
	logrus.Println("lalala", doubanID, clippingTitle, uid)
	// TODO: 自己改自己的，不要影响别人的笔记，这里暂时是全局改变
	_, err := db.DB.Exec("UPDATE clippings SET book_id = $1 WHERE title = $2", doubanID, clippingTitle)
	return err
}
