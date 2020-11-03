package model

import (
	"errors"
	"strconv"
	"time"

	"github.com/sirupsen/logrus"

	"github.com/clippingkk/clippingkk-api/db"
	"github.com/clippingkk/clippingkk-api/utils"
)

// Clipping is a book clipping item
type Clipping struct {
	ID      int    `json:"id" db:"id"`
	Title   string `json:"title" db:"title"`
	Content string `json:"content" db:"content"`
	BookID  string `json:"bookId" gorm:"column:book_id"`
	PageAt  string `json:"pageAt" gorm:"column:page_at"`
	DataID  string `json:"dataId" gorm:"column:data_id"`
	Visible bool   `json:"visible" gorm:"column:visible"`
	// user id
	CreatedBy int       `json:"createdBy" gorm:"column:created_by"`
	CreatedAt time.Time `json:"createdAt" gorm:"column:created_at"`
	UpdatedAt time.Time `json:"updatedAt" gorm:"column:updated_at"`
	Sequence  int       `json:"seq" gorm:"column:seq" db:"seq"`
}

func (Clipping) TableName() string {
	return "clippings"
}

type ClippingID = int

type ClippingService interface {
	Create(clipping *Clipping) error
	Comments(uid int, take, from int) ([]*Comment, error)
	HasCount(uid int) (int, error)
	Load(c *Clipping) error
	// 根据书名，获取对应的 clippings
	ClippingsByBook(doubanID string, uid int, take, from int) ([]*Clipping, error)
	AssocClippingsWithBook(doubanID string, clippingTitle string, uid int) error
	HomelessBooks(limit, offset int) ([]string, error)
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
	ID int `json:"id"`
}

func (s *clippingService) HasCount(uid int) (int, error) {
	var count int

	if err := db.DB.Get(&count, "SELECT count(*) FROM clippings WHERE created_by=$1", uid); err != nil {
		return 0, err
	}

	return count, nil
}

func (s *clippingService) HomelessBooks(limit, offset int) (result []string, err error) {

	err = conn.Debug().Model(&Clipping{}).
		Where("book_id = ?", "0").
		Limit(limit).
		Offset(offset).
		Distinct("title").
		Pluck("title", &result).
		Error

	return

	err = db.DB.Select(&result, "select distinct(title) from clippings where book_id = '0' limit $1 OFFSET $2", limit, offset)
	return
}

// Create a clipping
func (s *clippingService) Create(c *Clipping) error {
	if c.Content == "" || c.BookID == "" || c.PageAt == "" || c.CreatedBy == 0 {
		return errors.New("column should not be empty")
	}

	dataID := utils.Sha256Encode(c.Content + c.PageAt + strconv.Itoa(c.CreatedBy))
	c.DataID = dataID
	c.Sequence = -1
	return conn.Create(c).Error
}

func (s *clippingService) Load(c *Clipping) error {
	err := db.DB.Get(c, "SELECT id, title, content, book_id, page_at, data_id, created_by, seq FROM clippings WHERE id=$1", c.ID)
	c.Title = utils.TrimChineseComma(c.Title)
	c.Content = utils.TrimChineseComma(c.Content)
	return err
}

// Comments will return a set of comment that belongs to this clipping
func (s *clippingService) Comments(clippingID int, take, from int) ([]*Comment, error) {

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
		var userID int
		var commentID, commentCreatedBy int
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

func (s *clippingService) ClippingsByBook(doubanID string, uid int, take, from int) ([]*Clipping, error) {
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
func (s *clippingService) AssocClippingsWithBook(doubanID string, clippingTitle string, uid int) error {
	logrus.Println("lalala", doubanID, clippingTitle, uid)
	// TODO: 自己改自己的，不要影响别人的笔记，这里暂时是全局改变
	_, err := db.DB.Exec("UPDATE clippings SET book_id = $1 WHERE title = $2", doubanID, clippingTitle)
	return err
}

func FetchClippings(userID, limit, offset int, visible *bool) (result []Clipping, err error) {

	stat := conn.
		Model(&Clipping{}).
		Where("created_by = ?", userID)
	if visible != nil {
		stat = stat.Where("visible = ?", *visible)
	}
	err = stat.
		Limit(limit).
		Offset(offset).
		Order("id DESC").
		Find(&result).
		Error
	return
}

func FetchClippingsCount(userID int) (int, error) {
	var c int64
	err := conn.Model(&Clipping{}).Where("created_by = ?", userID).Count(&c).Error
	return int(c), err
}

func (c *Clipping) Load() error {
	return conn.Find(c).Error
}

func (c *Clipping) UpdateBookID(doubanID int) error {
	c.BookID = strconv.Itoa(doubanID)
	return conn.
		Model(&Clipping{}).
		Where("title = ?", c.Title).
		UpdateColumn("book_id", c.BookID).
		Error
}
