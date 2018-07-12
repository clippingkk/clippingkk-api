package model

import (
	"errors"

	"git.annatarhe.com/kindle-viewer/api/app/db"
)

// Clipping is a book clipping item
type Clipping struct {
	ID      int    `json:"id"`
	Content string `json:"content"`
	BookID  string `json:"bookId"`
	PageAt  string `json:"pageAt"`
	// user id
	CreatedBy int `json:"createdBy"`
}

// Create a clipping
func (c *Clipping) Create() error {
	if c.Content == "" || c.BookID == "" || c.PageAt == "" || c.CreatedBy == 0 {
		return errors.New("column should not be empty")
	}

	result, err := db.DB.Exec("INSERT INTO clippings(content, book_id, page_at, created_by) VALUES($1, $2, $3, $4) RETURNING id", c.Content, c.BookID, c.PageAt, c.CreatedBy)
	if err != nil {
		return err
	}

	id, _ := result.LastInsertId()
	if id != 0 {
		c.ID = int(id)
	}

	return nil
}
