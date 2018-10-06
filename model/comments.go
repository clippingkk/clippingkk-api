package model

import (
	"errors"

	"git.annatarhe.com/kindle-viewer/clippingkk-api/db"
)

// Comment is a sub content that belongs to a clip
type Comment struct {
	ID        int64    `json:"id"`
	BelongsTo int64    `json:"belongsTo" db:"belongs_to"`
	CreatedBy int64    `json:"createdBy" db:"created_by"`
	Content   string   `json:"content" db:"content"`
	Author    User     `json:"author"`
	Clipping  Clipping `json:"clipping"`
}

type CommentService interface {
	Create(comment *Comment) error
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

	var id int64
	if err := db.DB.QueryRow("INSERT INTO comments(belongs_to, created_by, content) VALUES($1, $2, $3) RETURNING id").Scan(&id); err != nil {
		return err
	}

	if id != 0 {
		c.ID = id
	}

	return nil
}
