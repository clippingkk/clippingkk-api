package model

import (
	"errors"
	"time"

	"github.com/clippingkk/clippingkk-api/db"
)

// Comment is a sub content that belongs to a clip
type Comment struct {
	ID        int    `json:"id"`
	BelongsTo int    `json:"belongsTo" gorm:"column:belongs_to"`
	CreatedBy int    `json:"createdBy" gorm:"column:created_by"`
	Content   string `json:"content"`
	Enabled   bool
	ReplyTo   int        `gorm:"column:reply_to"`
	CreatedAt time.Time  `gorm:"column:created_at"`
	UpdatedAt time.Time  `gorm:"column:updated_at"`
	DeletedAt *time.Time `gorm:"column:deleted_at"`
}

type CommentService interface {
	Create(comment *Comment) error
	FetchByClipping(cid, limit, lastID int) ([]Comment, error)
	FetchByUser(uid, limit, lastID int) ([]Comment, error)
}

type commentService struct{}

func NewCommentService() CommentService {
	return &commentService{}
}

// Create a new comment
func (s commentService) Create(c *Comment) error {

	if c.BelongsTo == 0 || c.CreatedBy == 0 || c.Content == "" {
		return errors.New("column should not be empty")
	}

	var id int
	if err := db.DB.QueryRow("INSERT INTO comments(belongs_to, created_by, content) VALUES($1, $2, $3) RETURNING id").Scan(&id); err != nil {
		return err
	}

	if id != 0 {
		c.ID = id
	}

	return nil
}

func (s commentService) FetchByClipping(cid, limit, lastID int) (result []Comment, err error) {
	err = conn.
		Where("belongs_to = ?", cid).
		Where("enabled = ?", true).
		Where("id < ?", lastID).
		Order("id DESC").
		Limit(limit).
		Find(&result).
		Error
	return
}

func (s commentService) FetchByUser(uid, limit, lastID int) (result []Comment, err error) {
	err = conn.
		Where("created_by = ?", uid).
		Where("enabled = ?", true).
		Where("id < ?", lastID).
		Order("id DESC").
		Limit(limit).
		Find(&result).
		Error
	return
}

func (c *Comment) Create() error {
	return conn.Create(c).Error
}
