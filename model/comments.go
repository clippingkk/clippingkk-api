package model

import (
	"errors"

	"git.annatarhe.com/kindle-viewer/clippingkk-api/db"
)

// Comment is a sub content that belongs to a clip
type Comment struct {
	ID        int64    `json:"id"`
	BelongsTo int64    `json:"belongsTo"`
	CreatedBy int64    `json:"createdBy"`
	Content   string   `json:"content"`
	Author    User     `json:"author"`
	Clipping  Clipping `json:"clipping"`
}

// Create a new comment
func (c *Comment) Create() error {

	if c.BelongsTo == 0 || c.CreatedBy == 0 || c.Content == "" {
		return errors.New("column should not be empty")
	}

	result, err := db.DB.Exec("INSERT INTO comments(belongs_to, created_by, content) VALUES($1, $2, $3) RETURNING id")

	if err != nil {
		return err
	}

	id, _ := result.LastInsertId()

	if id != 0 {
		c.ID = id
	}

	return nil

}
